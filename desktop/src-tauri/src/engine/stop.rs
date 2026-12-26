use std::path::Path;
use std::sync::atomic::Ordering;
use std::time::{Duration, Instant};

use tauri::{AppHandle, Manager};

use super::process::Engine;
use super::{data_dir, stale};

const GRACE: Duration = Duration::from_secs(3);
const CHECK_EVERY: Duration = Duration::from_millis(20);

pub fn stop(app: &AppHandle) {
    if let Ok(dir) = data_dir(app) {
        end(&app.state::<Engine>(), &dir, GRACE);
    }
}

fn end(engine: &Engine, dir: &Path, grace: Duration) {
    drop(engine.child.lock().unwrap().take());
    if !ends_within(engine, grace) {
        stale::kill(dir);
    }
}

fn ends_within(engine: &Engine, time: Duration) -> bool {
    let started = Instant::now();
    while engine.running.load(Ordering::SeqCst) {
        if started.elapsed() >= time {
            return false;
        }
        std::thread::sleep(CHECK_EVERY);
    }
    true
}

#[cfg(all(test, unix))]
mod tests {
    use std::path::PathBuf;
    use std::process::Command;

    use tauri::test::{mock_builder, mock_context, noop_assets, MockRuntime};
    use tauri::App;
    use tauri_plugin_shell::ShellExt;

    use super::*;
    use crate::engine::process::keep;

    const PATIENCE: Duration = Duration::from_secs(20);

    fn app_with_engine(name: &str) -> (App<MockRuntime>, PathBuf) {
        let dir = std::env::temp_dir().join(format!("syncy {name} {}", std::process::id()));
        std::fs::create_dir_all(&dir).unwrap();
        std::os::unix::fs::symlink("/bin/sh", dir.join("syncyd")).unwrap();
        let app = mock_builder()
            .manage(Engine::default())
            .plugin(tauri_plugin_shell::init())
            .build(mock_context(noop_assets()))
            .unwrap();
        let standin = app.shell().command(dir.join("syncyd"));
        let standin = standin.args(["-c", "read line", "--data-dir"]).arg(&dir);
        let (rx, child) = standin.spawn().unwrap();
        app.state::<Engine>().running.store(true, Ordering::SeqCst);
        keep(app.handle(), &dir, rx, child);
        (app, dir)
    }

    #[test]
    fn lets_an_engine_end_by_itself() {
        let (app, dir) = app_with_engine("asked");
        let engine = app.state::<Engine>();
        assert!(!ends_within(&engine, Duration::from_millis(200)));
        end(&engine, &dir, PATIENCE);
        assert!(ends_within(&engine, Duration::ZERO));
        std::fs::remove_dir_all(dir).unwrap();
    }

    #[test]
    fn kills_a_frozen_engine_after_the_grace_period() {
        let (app, dir) = app_with_engine("frozen");
        let pid = std::fs::read_to_string(dir.join(stale::PID_FILE)).unwrap();
        let frozen = Command::new("kill").args(["-STOP", &pid]).status();
        assert!(frozen.unwrap().success());
        let engine = app.state::<Engine>();
        let (grace, asked) = (Duration::from_millis(500), Instant::now());
        end(&engine, &dir, grace);
        assert!(asked.elapsed() >= grace);
        assert!(ends_within(&engine, PATIENCE));
        std::fs::remove_dir_all(dir).unwrap();
    }
}
