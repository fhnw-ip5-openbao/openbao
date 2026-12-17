package checks

import "context"

type customCheck struct {
	name      CheckName
	before    []string
	afterNode []string
	after     []string
}

func NewCustomCheck(before []string, afterNode []string, after []string) Check {
	return &customCheck{
		name:      "custom-check",
		before:    before,
		afterNode: afterNode,
		after:     after,
	}
}

func (c customCheck) Name() CheckName {
	return c.name
}

func (c customCheck) Before(ctx context.Context, checkCtx *CheckContext) error {
	// TODO (P5): run custom bash checks
	return nil
}

func (c customCheck) AfterNode(ctx context.Context, checkCtx *CheckContext) error {
	// TODO (P5): run custom bash checks
	return nil
}

func (c customCheck) After(ctx context.Context, checkCtx *CheckContext) error {
	// TODO (P5): run custom bash checks
	return nil
}

var _ Check = customCheck{}
