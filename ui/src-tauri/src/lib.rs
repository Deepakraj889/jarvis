use std::process::Command;

#[tauri::command]
fn greet(name: &str) -> String {
    format!("Hello, {}. I'm Jarvis.", name)
}

#[tauri::command]
fn daemon_status() -> String {
    let output = Command::new("jarvis").arg("status").output();

    match output {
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

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .invoke_handler(tauri::generate_handler![greet, daemon_status])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
