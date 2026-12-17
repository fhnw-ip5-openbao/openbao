package upgrade

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/openbao/openbao/sdk/v2/helper/testhelpers/upgrade/checks"
	"sigs.k8s.io/yaml"
)

func LoadScenario(path string) (*ScenarioConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read scenario file %q: %v", path, err)
	}

	var raw ScenarioConfigRaw
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to unmarshal scenario file %q: %v", path, err)
	}

	return validateAndParse(&raw)
}

func LoadScenariosFromDir(dir string) ([]*ScenarioConfig, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read scenarios in dir %q: %v", dir, err)
	}

	var scenarios []*ScenarioConfig
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".yml" && ext != ".yaml" {
			continue
		}
		scenario, err := LoadScenario(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		scenarios = append(scenarios, scenario)
	}

	return scenarios, nil
}

func validateAndParse(raw *ScenarioConfigRaw) (*ScenarioConfig, error) {
	name := strings.TrimSpace(raw.Name)
	if name == "" {
		return nil, fmt.Errorf("scenario validation failed due to empty name")
	}
	if raw.Nodes <= 0 {
		return nil, fmt.Errorf("scenario %q: 'nodes' must be > 0", name)
	}
	if raw.Storage == "" {
		return nil, fmt.Errorf("scenario %q: 'storage' must be set", name)
	}
	if raw.Seal == "" {
		return nil, fmt.Errorf("scenario %q: 'seal' must be set", name)
	}

	var mode UpgradeMode
	if raw.Nodes == 1 {
		mode = UpgradeModeInPlace
	} else {
		mode = UpgradeModeRolling
	}

	custom := &raw.Checks.Custom
	hasCustom := len(custom.Before) > 0 || len(custom.AfterNode) > 0 || len(custom.After) > 0

	if len(raw.Checks.Predefined) == 0 && !hasCustom {
		return nil, fmt.Errorf("scenario %q: no checks given", name)
	}

	allChecks, err := checks.FromCheckNames(raw.Checks.Predefined)
	if err != nil {
		return nil, fmt.Errorf("scenario %q: %w", name, err)
	}

	if hasCustom {
		customCheck := checks.NewCustomCheck(raw.Checks.Custom.Before, raw.Checks.Custom.AfterNode, raw.Checks.Custom.After)
		allChecks = append(allChecks, customCheck)
	}

	return &ScenarioConfig{
		Name:        name,
		Nodes:       raw.Nodes,
		Storage:     raw.Storage,
		Seal:        raw.Seal,
		UpgradeMode: mode,
		Checks:      allChecks,
	}, nil
}
