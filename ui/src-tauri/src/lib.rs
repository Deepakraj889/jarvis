use std::process::Command;
use tauri::Manager;

#[tauri::command]
fn greet(name: &str) -> String {
    format!("Hello, {}. I'm Jarvis.", name)
}

#[tauri::command]
fn daemon_status() -> String {
    match Command::new("jarvis").arg("status").output() {
        Ok(out) => {
            let status = String::from_utf8_lossy(&out.stdout).to_string();
            if status.contains("running") {
                "running".to_string()
            } else {
                "stopped".to_string()
            }
        }
        Err(_) => "disconnected".to_string(),
    }
}

#[tauri::command]
fn probe_gpu() -> serde_json::Value {
    let capabilities = vec!["webgpu", "webgl2", "canvas2d"];
    let selected = if cfg!(target_os = "windows") || cfg!(target_os = "macos") {
        "webgpu"
    } else {
        "webgl2"
    };
    serde_json::json!({
        "capabilities": capabilities,
        "selected": selected,
        "tier": if selected == "webgpu" { 3 } else if selected == "webgl2" { 2 } else { 1 }
    })
}

#[tauri::command]
fn agent_state() -> serde_json::Value {
    serde_json::json!({
        "mode": "active",
        "thinking": false,
        "speaking": false,
        "last_event": "system_ready",
        "sphere_color": [0.2, 0.6, 1.0],
        "sphere_intensity": 0.8,
        "ripple": false,
        "trace_id": 0
    })
}

#[tauri::command]
fn toggle_window(window: tauri::Window) {
    if window.is_visible().unwrap_or(false) {
        let _ = window.hide();
    } else {
        let _ = window.show();
        let _ = window.set_focus();
    }
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .setup(|app| {
            let handle = app.handle();

            let show = tauri::menu::MenuItemBuilder::with_id("show", "Show Jarvis")
                .build(handle)
                .unwrap();
            let quit = tauri::menu::MenuItemBuilder::with_id("quit", "Quit")
                .build(handle)
                .unwrap();
            let menu = tauri::menu::MenuBuilder::new(handle)
                .item(&show)
                .item(&quit)
                .build()
                .unwrap();

            let _tray = tauri::tray::TrayIconBuilder::new()
                .tooltip("Jarvis")
                .menu(&menu)
                .on_menu_event(move |_app, event| match event.id.as_ref() {
                    "show" => {
                        if let Some(w) = _app.get_webview_window("main") {
                            let _ = w.show();
                            let _ = w.set_focus();
                        }
                    }
                    "quit" => _app.exit(0),
                    _ => {}
                })
                .build(app)?;

            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            greet,
            daemon_status,
            probe_gpu,
            agent_state,
            toggle_window,
        ])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
