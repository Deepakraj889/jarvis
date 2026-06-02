package tools

import (
	"context"
	"time"
)

type AccountDeleteTool struct{}

func NewAccountDeleteTool() Tool {
	return &AccountDeleteTool{}
}

func (t *AccountDeleteTool) Name() string {
	return "account_delete"
}

func (t *AccountDeleteTool) Description() string {
	return "Delete user account (requires double confirmation)"
}

func (t *AccountDeleteTool) PermissionLevel() int {
	return 2
}

func (t *AccountDeleteTool) Timeout() time.Duration {
	return 30 * time.Second
}

func (t *AccountDeleteTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	accountID, _ := input["account_id"].(string)
	confirm, _ := input["confirm"].(string)
	doubleConfirm, _ := input["double_confirm"].(string)

	if accountID == "" {
		return &Result{Success: false, Error: "account_id is required"}, nil
	}

	if confirm != "yes" {
		return &Result{Success: false, Error: "first confirmation required: set confirm=\"yes\""}, nil
	}

	if doubleConfirm != "yes" {
		return &Result{Success: false, Error: "second confirmation required: set double_confirm=\"yes\" to confirm account deletion"}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"account_id": accountID,
		"deleted":    true,
	}}, nil
}

type AccountModifyTool struct{}

func NewAccountModifyTool() Tool {
	return &AccountModifyTool{}
}

func (t *AccountModifyTool) Name() string {
	return "account_modify"
}

func (t *AccountModifyTool) Description() string {
	return "Modify account settings"
}

func (t *AccountModifyTool) PermissionLevel() int {
	return 2
}

func (t *AccountModifyTool) Timeout() time.Duration {
	return 15 * time.Second
}

func (t *AccountModifyTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	accountID, _ := input["account_id"].(string)
	setting, _ := input["setting"].(string)
	value, _ := input["value"].(string)

	if accountID == "" {
		return &Result{Success: false, Error: "account_id is required"}, nil
	}
	if setting == "" {
		return &Result{Success: false, Error: "setting is required"}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"account_id": accountID,
		"setting":    setting,
		"value":      value,
		"updated":    true,
	}}, nil
}
