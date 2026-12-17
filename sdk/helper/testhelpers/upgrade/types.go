package upgrade

import "github.com/openbao/openbao/sdk/v2/helper/testhelpers/upgrade/checks"

type UpgradeMode string

const (
	UpgradeModeInPlace UpgradeMode = "in-place"
	UpgradeModeRolling UpgradeMode = "rolling"
)

type ScenarioCustomCheckRaw struct {
	Before    []string `yaml:"before"`
	AfterNode []string `yaml:"after_node"`
	After     []string `yaml:"after"`
}

type ScenarioChecksRaw struct {
	Predefined []string               `yaml:"predefined"`
	Custom     ScenarioCustomCheckRaw `yaml:"custom"`
}

type ScenarioConfigRaw struct {
	Name    string            `yaml:"name"`
	Nodes   int               `yaml:"nodes"`
	Storage string            `yaml:"storage"`
	Seal    string            `yaml:"seal"`
	Checks  ScenarioChecksRaw `yaml:"checks"`
	//UpgradeMode UpgradeMode `yaml:"upgrade_mode"` // TODO (P5): really needed? (1 node = in-place, >1 nodes = rolling...)
	Before    []string `yaml:"before"`
	AfterNode []string `yaml:"after_node"`
	After     []string `yaml:"after"`
}
type ScenarioConfig struct {
	Name        string
	Nodes       int
	Storage     string
	Seal        string
	UpgradeMode UpgradeMode
	Checks      []checks.Check
}
