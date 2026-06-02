package tools

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

type OSSettingModifyTool struct{}

func NewOSSettingModifyTool() Tool {
	return &OSSettingModifyTool{}
}

func (t *OSSettingModifyTool) Name() string {
	return "os_setting_modify"
}

func (t *OSSettingModifyTool) Description() string {
	return "Modify OS settings (volume, wallpaper, screensaver) - EXPERIMENTAL"
}

func (t *OSSettingModifyTool) PermissionLevel() int {
	return 1
}

func (t *OSSettingModifyTool) Timeout() time.Duration {
	return 15 * time.Second
}

func (t *OSSettingModifyTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	setting, _ := input["setting"].(string)
	value, _ := input["value"].(string)

	if setting == "" {
		return &Result{Success: false, Error: "setting is required (volume, wallpaper, screensaver)"}, nil
	}

	data := map[string]interface{}{
		"setting":      setting,
		"value":        value,
		"experimental": true,
	}

	switch setting {
	case "volume":
		level, _ := input["level"].(string)
		data["level"] = level
		if runtime.GOOS == "windows" {
			exec.CommandContext(ctx, "cmd", "/c", fmt.Sprintf("nircmd setvolume 0 %s", level)).Start()
		}

	case "wallpaper":
		path, _ := input["path"].(string)
		data["path"] = path
		if runtime.GOOS == "windows" && path != "" {
			exec.CommandContext(ctx, "cmd", "/c", fmt.Sprintf("rundll32.exe user32.dll,UpdatePerUserSystemParameters 1, True")).Start()
		}

	case "screensaver":
		action, _ := input["action"].(string)
		data["action"] = action
		if runtime.GOOS == "windows" {
			switch action {
			case "start":
				exec.CommandContext(ctx, "cmd", "/c", "start /min scrnsave.scr /s").Start()
			case "configure":
				exec.CommandContext(ctx, "cmd", "/c", "rundll32.exe shell32.dll,Control_RunDLL desk.cpl,screensaver,@screensaver").Start()
			}
		}

	default:
		return &Result{Success: false, Error: fmt.Sprintf("unknown setting: %s (supported: volume, wallpaper, screensaver)", setting)}, nil
	}

	return &Result{Success: true, Data: data}, nil
}

type ServiceInstallTool struct{}

func NewServiceInstallTool() Tool {
	return &ServiceInstallTool{}
}

func (t *ServiceInstallTool) Name() string {
	return "service_install"
}

func (t *ServiceInstallTool) Description() string {
	return "Install, start, or stop system services"
}

func (t *ServiceInstallTool) PermissionLevel() int {
	return 2
}

func (t *ServiceInstallTool) Timeout() time.Duration {
	return 30 * time.Second
}

func (t *ServiceInstallTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	name, _ := input["name"].(string)
	action, _ := input["action"].(string)

	if name == "" {
		return &Result{Success: false, Error: "name is required"}, nil
	}
	if action == "" {
		action = "start"
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		switch action {
		case "install":
			binPath, _ := input["bin_path"].(string)
			if binPath == "" {
				return &Result{Success: false, Error: "bin_path required for install"}, nil
			}
			cmd = exec.CommandContext(ctx, "sc", "create", name, "binPath=", binPath)
		case "start":
			cmd = exec.CommandContext(ctx, "net", "start", name)
		case "stop":
			cmd = exec.CommandContext(ctx, "net", "stop", name)
		case "restart":
			exec.CommandContext(ctx, "net", "stop", name).Run()
			cmd = exec.CommandContext(ctx, "net", "start", name)
		default:
			return &Result{Success: false, Error: fmt.Sprintf("unsupported action: %s", action)}, nil
		}

	default:
		switch action {
		case "install":
			return &Result{Success: false, Error: "service install not supported on this OS"}, nil
		case "start":
			cmd = exec.CommandContext(ctx, "systemctl", "start", name)
		case "stop":
			cmd = exec.CommandContext(ctx, "systemctl", "stop", name)
		case "restart":
			cmd = exec.CommandContext(ctx, "systemctl", "restart", name)
		default:
			return &Result{Success: false, Error: fmt.Sprintf("unsupported action: %s", action)}, nil
		}
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return &Result{
			Success: false,
			Data:    map[string]interface{}{"output": string(output)},
			Error:   fmt.Sprintf("service %s %s failed: %s", action, name, err.Error()),
		}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"name":   name,
		"action": action,
		"output": string(output),
	}}, nil
}
