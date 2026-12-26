use std::error::Error;
use std::sync::atomic::{AtomicBool, Ordering};

use tauri::{AppHandle, Manager};
use tauri_plugin_shell::process::CommandEvent;
use tauri_plugin_shell::ShellExt;

use super::{data_dir, stale, API_ADDR};

#[derive(Default)]
pub struct Engine {
    running: AtomicBool,
}

#[tauri::command(async)]
pub fn start_engine(app: AppHandle) -> Result<(), String> {
    start(&app).map_err(|e| e.to_string())
}

pub fn start(app: &AppHandle) -> Result<(), Box<dyn Error>> {
    let engine = app.state::<Engine>();
    if engine.running.swap(true, Ordering::SeqCst) {
        return Ok(());
    }
    let started = spawn(app);
    if started.is_err() {
        engine.running.store(false, Ordering::SeqCst);
    }
    started
}

fn spawn(app: &AppHandle) -> Result<(), Box<dyn Error>> {
    let dir = data_dir(app)?;
    stale::stop(&dir);
    let (mut rx, child) = app
        .shell()
        .sidecar("syncyd")?
        .args(["--data-dir", &dir.to_string_lossy(), "--api", API_ADDR])
        .spawn()?;
    let _ = std::fs::write(dir.join(stale::PID_FILE), child.pid().to_string());
    let app = app.clone();
    tauri::async_runtime::spawn(async move {
        let _child = child;
        while let Some(event) = rx.recv().await {
            if matches!(event, CommandEvent::Terminated(_)) {
                break;
            }
        }
        app.state::<Engine>().running.store(false, Ordering::SeqCst);
    });
    Ok(())
}
