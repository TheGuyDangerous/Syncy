use std::error::Error;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Mutex;
use std::time::{Duration, Instant};

use sysinfo::{Pid, ProcessesToUpdate, Signal, System};
use tauri::{AppHandle, Manager};
use tauri_plugin_shell::process::CommandEvent;
use tauri_plugin_shell::ShellExt;

use super::{data_dir, stale, API_ADDR};

#[derive(Default)]
pub struct Engine {
    running: AtomicBool,
    pid: Mutex<Option<u32>>,
}

const EXIT_GRACE: Duration = Duration::from_secs(3);

pub fn stop(app: &AppHandle) {
    let pid = app
        .state::<Engine>()
        .pid
        .lock()
        .ok()
        .and_then(|mut pid| pid.take());
    if let Some(pid) = pid {
        end(pid, EXIT_GRACE);
    }
}

fn end(pid: u32, grace: Duration) {
    let Ok(mut system) = System::new() else {
        return;
    };
    let pid = Pid::from_u32(pid);
    let refresh = |system: &mut System| {
        system.refresh_processes(ProcessesToUpdate::Some(&[pid]), true);
    };
    refresh(&mut system);
    let Some(process) = system.process(pid) else {
        return;
    };
    if process.kill_with(Signal::Term) != Some(true) {
        let _ = process.kill_and_wait();
        return;
    }
    let deadline = Instant::now() + grace;
    while Instant::now() < deadline {
        std::thread::sleep(Duration::from_millis(50));
        refresh(&mut system);
        if system.process(pid).is_none() {
            return;
        }
    }
    if let Some(process) = system.process(pid) {
        let _ = process.kill_and_wait();
    }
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
    if let Ok(mut pid) = app.state::<Engine>().pid.lock() {
        *pid = Some(child.pid());
    }
    let app = app.clone();
    tauri::async_runtime::spawn(async move {
        let _child = child;
        while let Some(event) = rx.recv().await {
            if matches!(event, CommandEvent::Terminated(_)) {
                break;
            }
        }
        let engine = app.state::<Engine>();
        if let Ok(mut pid) = engine.pid.lock() {
            *pid = None;
        }
        engine.running.store(false, Ordering::SeqCst);
    });
    Ok(())
}

#[cfg(all(test, unix))]
mod tests {
    use std::os::unix::process::CommandExt;
    use std::process::{Child, Command, Stdio};

    use super::*;

    fn standin(script: &str) -> Child {
        let child = Command::new("/bin/sh")
            .arg0("syncyd")
            .args(["-c", script])
            .stdout(Stdio::piped())
            .spawn()
            .unwrap();
        std::thread::sleep(Duration::from_millis(300));
        child
    }

    #[test]
    fn ends_an_engine_that_exits_when_asked() {
        let mut child = standin("sleep 30 & wait");
        let started = Instant::now();
        end(child.id(), Duration::from_secs(5));
        assert!(!matches!(child.try_wait(), Ok(None)));
        assert!(started.elapsed() < Duration::from_secs(5));
    }

    #[test]
    fn kills_an_engine_that_ignores_the_request() {
        let mut child = standin("trap '' TERM; while :; do sleep 1; done");
        end(child.id(), Duration::from_millis(500));
        assert!(!matches!(child.try_wait(), Ok(None)));
    }
}
