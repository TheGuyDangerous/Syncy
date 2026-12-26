use std::ffi::{OsStr, OsString};
use std::path::Path;

use sysinfo::{Pid, Process, ProcessRefreshKind, ProcessesToUpdate, System, UpdateKind};

pub const PID_FILE: &str = "syncyd.pid";

pub fn stop(dir: &Path) {
    with_engine_of(dir, |engine| {
        let _ = engine.kill_and_wait();
    });
}

pub fn kill(dir: &Path) {
    with_engine_of(dir, |engine| {
        engine.kill();
    });
}

fn with_engine_of(dir: &Path, end: impl FnOnce(&Process)) {
    let Some(pid) = saved_pid(dir) else {
        return;
    };
    let Ok(mut system) = System::new() else {
        return;
    };
    system.refresh_processes_specifics(
        ProcessesToUpdate::Some(&[pid]),
        true,
        ProcessRefreshKind::nothing().with_cmd(UpdateKind::Always),
    );
    if let Some(process) = system.process(pid) {
        if is_engine_of(dir, process.cmd()) {
            end(process);
        }
    }
}

fn saved_pid(dir: &Path) -> Option<Pid> {
    let raw = std::fs::read_to_string(dir.join(PID_FILE)).ok()?;
    raw.trim().parse().ok()
}

fn is_engine_of(dir: &Path, command: &[OsString]) -> bool {
    let Some((program, args)) = command.split_first() else {
        return false;
    };
    Path::new(program).file_stem() == Some(OsStr::new("syncyd"))
        && args
            .windows(2)
            .any(|pair| pair[0] == "--data-dir" && pair[1] == dir.as_os_str())
}

#[cfg(all(test, unix))]
mod tests {
    use std::io::Error;
    use std::os::unix::process::CommandExt;
    use std::path::PathBuf;
    use std::process::{Child, Command, Stdio};

    use super::*;

    fn data_dir(name: &str) -> PathBuf {
        let dir = std::env::temp_dir().join(format!("syncy {name} {}", std::process::id()));
        std::fs::create_dir_all(&dir).unwrap();
        dir
    }

    fn waiting_process(name: &str, dir: &Path) -> Result<Child, Error> {
        Command::new("/bin/sh")
            .arg0(name)
            .args(["-c", "read line", "--data-dir"])
            .arg(dir)
            .stdin(Stdio::piped())
            .spawn()
    }

    fn survives(name: &str, started_with: &Path, dir: &Path) -> bool {
        let mut child = waiting_process(name, started_with).unwrap();
        std::fs::write(dir.join(PID_FILE), child.id().to_string()).unwrap();
        std::thread::sleep(std::time::Duration::from_millis(200));
        stop(dir);
        let alive = matches!(child.try_wait(), Ok(None));
        let _ = child.kill();
        let _ = child.wait();
        alive
    }

    #[test]
    fn stops_only_the_engine_of_this_data_folder() {
        let (dir, other) = (data_dir("own"), data_dir("other"));
        assert!(!survives("/opt/Syncy/syncyd", &dir, &dir));
        assert!(survives("/opt/Syncy/syncyd", &other, &dir));
        assert!(survives("/usr/bin/editor", &dir, &dir));
        for used in [dir, other] {
            std::fs::remove_dir_all(used).unwrap();
        }
    }
}
