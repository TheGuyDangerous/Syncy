pub mod process;
mod stale;
pub mod stop;

use std::error::Error;
use std::path::PathBuf;

use tauri::Manager;

const API_ADDR: &str = "127.0.0.1:22062";

#[derive(serde::Serialize)]
pub struct DaemonInfo {
    base_url: String,
    token: String,
}

#[tauri::command]
pub fn daemon_info(app: tauri::AppHandle) -> Result<DaemonInfo, String> {
    let dir = data_dir(&app).map_err(|e| e.to_string())?;
    let token = std::fs::read_to_string(dir.join("api-token")).map_err(|e| e.to_string())?;
    Ok(DaemonInfo {
        base_url: format!("http://{API_ADDR}"),
        token: token.trim().to_string(),
    })
}

fn data_dir(app: &tauri::AppHandle) -> Result<PathBuf, Box<dyn Error>> {
    let dir = app.path().app_data_dir()?.join("engine");
    std::fs::create_dir_all(&dir)?;
    Ok(dir)
}
