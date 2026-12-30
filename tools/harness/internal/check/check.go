// Package check implements the repository validation rules documented in
// docs/standards/validation.md.
package check

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// Violation is one failed check with a remedy.
type Violation struct {
	Rule    string
	Path    string
	Problem string
	Fix     string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s  %s: %s\n    fix: %s", v.Rule, v.Path, v.Problem, v.Fix)
}

// Rule is a single validation rule.
type Rule struct {
	ID    string
	Check func(*Repo) []Violation
}

// Rules returns every rule, in execution order. Each ID must be documented in docs/standards/validation.md.
func Rules() []Rule {
	return []Rule{
		{"required-files", checkRequiredFiles},
		{"registry-schema", checkRegistrySchema},
		{"registry-adr-status", checkADRStatus},
		{"registry-adr-indexed", checkADRIndex},
		{"registry-enforced-by-exists", checkEnforcedBy},
		{"registry-supersession", checkSupersession},
		{"registry-history", checkHistory},
		{"catalog-schema", checkCatalogSchema},
		{"catalog-language", checkLanguages},
		{"catalog-matches-disk", checkCatalogDisk},
		{"catalog-deployable-files", checkDeployableFiles},
		{"catalog-depends-on", checkDependsOn},
		{"compose-ports-traefik-only", checkComposePorts},
		{"compose-docker-socket", checkDockerSocket},
		{"compose-no-name-link-ops-route", checkComposeRoutes},
		{"compose-image-digest", checkComposeImages},
		{"compose-hardening", checkHardening},
		{"compose-socket-proxy", checkSocketProxy},
		{"dockerfile-hardening", checkDockerfiles},
		{"ci-action-sha", checkActionPins},
		{"ci-workflow-hardening", checkWorkflowHardening},
		{"agent-role-sections", checkRoleSections},
		{"agent-scoped-files", checkScopedAgents},
		{"doc-links", checkLinks},
		{"doc-rules-table", checkRulesDocumented},
		{"doc-architecture-mentions", checkArchitectureMentions},
	}
}

// Repo is the loaded repository under validation.
type Repo struct {
	Root        string
	Registry    *Registry // active registry merged with the history file
	RegistryErr error
	History     *Registry // docs/decisions/history.yaml, nil when absent
	Catalog     *Catalog
	CatalogErr  error
}

const (
	registryPath   = "docs/decisions/registry.yaml"
	historyPath    = "docs/decisions/history.yaml"
	catalogPath    = "docs/catalog/services.yaml"
	validationPath = "docs/standards/validation.md"
)

// Load reads and parses the registry, its history and the catalog. Parse errors are kept for the schema rules to report.
func Load(root string) *Repo {
	r := &Repo{Root: root}
	r.Registry, r.RegistryErr = loadYAML[Registry](r, registryPath)
	if r.Registry != nil && r.exists(historyPath) {
		h, err := loadYAML[Registry](r, historyPath)
		if err != nil {
			r.Registry, r.RegistryErr = nil, fmt.Errorf("%s: %w", historyPath, err)
		} else {
			r.History = h
			r.Registry.Decisions = append(r.Registry.Decisions, h.Decisions...)
			r.Registry.Preferences = append(r.Registry.Preferences, h.Preferences...)
			r.Registry.Assumptions = append(r.Registry.Assumptions, h.Assumptions...)
			r.Registry.OpenQuestions = append(r.Registry.OpenQuestions, h.OpenQuestions...)
			r.Registry.ResolvedQuestions = append(r.Registry.ResolvedQuestions, h.ResolvedQuestions...)
			r.Registry.Changelog = append(r.Registry.Changelog, h.Changelog...)
		}
	}
	r.Catalog, r.CatalogErr = loadYAML[Catalog](r, catalogPath)
	return r
}

// Run executes all rules and returns the number of rules and the sorted violations.
func Run(root string) (int, []Violation) {
	r := Load(root)
	rules := Rules()
	var out []Violation
	for _, rule := range rules {
		out = append(out, rule.Check(r)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Rule != out[j].Rule {
			return out[i].Rule < out[j].Rule
		}
		return out[i].Path < out[j].Path
	})
	return len(rules), out
}

func loadYAML[T any](r *Repo, rel string) (*T, error) {
	data, err := r.read(rel)
	if err != nil {
		return nil, err
	}
	var v T
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // unknown keys are typos, not extensions
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *Repo) abs(rel string) string { return filepath.Join(r.Root, filepath.FromSlash(rel)) }

func (r *Repo) read(rel string) ([]byte, error) { return os.ReadFile(r.abs(rel)) }

func (r *Repo) exists(rel string) bool {
	_, err := os.Stat(r.abs(rel))
	return !errors.Is(err, fs.ErrNotExist)
}
