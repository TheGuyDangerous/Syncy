use std::path::PathBuf;
use std::sync::atomic::{AtomicBool, Ordering};
use std::time::Duration;

#[cfg(target_os = "macos")]
use tauri::menu::HELP_SUBMENU_ID;
use tauri::menu::{Menu, MenuItem, PredefinedMenuItem};
use tauri::tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent};
use tauri::window::Color;
#[cfg(target_os = "macos")]
use tauri::Emitter;
use tauri::{Manager, Theme, WindowEvent};
use tauri_plugin_autostart::MacosLauncher;
#[cfg(target_os = "macos")]
use tauri_plugin_opener::OpenerExt;
use tauri_plugin_shell::process::CommandEvent;
use tauri_plugin_shell::ShellExt;

#[cfg(target_os = "macos")]
const WEBSITE: &str = "https://github.com/TheGuyDangerous/Syncy";

const API_ADDR: &str = "127.0.0.1:22062";

// The window's own background, seen for a moment while it resizes or before the
// page has drawn. The same values as --chrome in src/styles/tokens.css.
const CHROME_LIGHT: Color = Color(237, 238, 241, 255);
const CHROME_DARK: Color = Color(20, 21, 23, 255);

// If the page never reports that it is ready, show the window anyway.
const SHOW_FALLBACK: Duration = Duration::from_secs(3);

#[derive(Default)]
struct WindowState {
    /// The window has been shown at least once.
    shown: AtomicBool,
    /// Closed in full screen: it hides when the system has left full screen.
    #[cfg(target_os = "macos")]
    hide_pending: AtomicBool,
}

#[derive(serde::Serialize)]
struct DaemonInfo {
    base_url: String,
    token: String,
}

#[tauri::command]
fn app_version() -> String {
    env!("CARGO_PKG_VERSION").to_string()
}

#[tauri::command]
fn daemon_info(app: tauri::AppHandle) -> Result<DaemonInfo, String> {
    let dir = engine_dir(&app).map_err(|e| e.to_string())?;
    let token = std::fs::read_to_string(dir.join("api-token")).map_err(|e| e.to_string())?;
    Ok(DaemonInfo {
        base_url: format!("http://{API_ADDR}"),
        token: token.trim().to_string(),
    })
}

fn engine_dir(app: &tauri::AppHandle) -> Result<PathBuf, Box<dyn std::error::Error>> {
    let dir = app.path().app_data_dir()?.join("engine");
    std::fs::create_dir_all(&dir)?;
    Ok(dir)
}

/// Follows the theme picked in the app: "light", "dark", or none for the system's.
/// The first call shows the window, which starts hidden so that nothing flashes.
#[tauri::command]
fn set_appearance(window: tauri::WebviewWindow, theme: Option<String>) {
    let forced = match theme.as_deref() {
        Some("light") => Some(Theme::Light),
        Some("dark") => Some(Theme::Dark),
        _ => None,
    };
    let _ = window.set_theme(forced);
    if let Some(theme) = forced.or_else(|| window.theme().ok()) {
        let _ = window.set_background_color(Some(chrome_color(theme)));
    }
    show_once(window.app_handle());
}

fn chrome_color(theme: Theme) -> Color {
    match theme {
        Theme::Dark => CHROME_DARK,
        _ => CHROME_LIGHT,
    }
}

fn show_once(app: &tauri::AppHandle) {
    if !app.state::<WindowState>().shown.load(Ordering::SeqCst) {
        show_main(app);
    }
}

fn show_main(app: &tauri::AppHandle) {
    let state = app.state::<WindowState>();
    state.shown.store(true, Ordering::SeqCst);
    #[cfg(target_os = "macos")]
    state.hide_pending.store(false, Ordering::SeqCst);
    if let Some(window) = app.get_webview_window("main") {
        let _ = window.unminimize();
        let _ = window.show();
        let _ = window.set_focus();
    }
}

/// Closing only hides the window; Syncy goes on in the tray.
fn hide_window(window: &tauri::Window) {
    #[cfg(target_os = "macos")]
    if leave_full_screen_then_hide(window) {
        return;
    }
    let _ = window.hide();
}

/// Hiding a full screen window leaves an empty space behind, so it has to leave
/// full screen first. The system animates that and reports the new state at the
/// start, not at the end, so this waits until the animation is over.
#[cfg(target_os = "macos")]
fn leave_full_screen_then_hide(window: &tauri::Window) -> bool {
    const LEAVE_FULL_SCREEN: Duration = Duration::from_secs(1);

    let state = window.state::<WindowState>();
    if state.hide_pending.load(Ordering::SeqCst) {
        return true;
    }
    if !window.is_fullscreen().unwrap_or(false) || window.set_fullscreen(false).is_err() {
        return false;
    }
    state.hide_pending.store(true, Ordering::SeqCst);
    let window = window.clone();
    std::thread::spawn(move || {
        std::thread::sleep(LEAVE_FULL_SCREEN);
        // Opening the window again in the meantime cancels this.
        if window
            .state::<WindowState>()
            .hide_pending
            .swap(false, Ordering::SeqCst)
        {
            let _ = window.hide();
        }
    });
    true
}

fn spawn_engine(app: &tauri::AppHandle) -> Result<(), Box<dyn std::error::Error>> {
    let dir = engine_dir(app)?;
    kill_stale_engine(&dir);
    let (mut rx, child) = app
        .shell()
        .sidecar("syncyd")?
        .args(["--data-dir", &dir.to_string_lossy(), "--api", API_ADDR])
        .spawn()?;
    let _ = std::fs::write(dir.join("syncyd.pid"), child.pid().to_string());
    tauri::async_runtime::spawn(async move {
        let _child = child;
        while let Some(event) = rx.recv().await {
            if matches!(event, CommandEvent::Terminated(_)) {
                break;
            }
        }
    });
    Ok(())
}

fn kill_stale_engine(dir: &std::path::Path) {
    let Ok(raw) = std::fs::read_to_string(dir.join("syncyd.pid")) else {
        return;
    };
    let Ok(pid) = raw.trim().parse::<u32>() else {
        return;
    };
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        let _ = std::process::Command::new("taskkill")
            .args(["/F", "/PID", &pid.to_string()])
            .creation_flags(0x0800_0000)
            .output();
    }
    #[cfg(not(windows))]
    {
        let _ = std::process::Command::new("kill")
            .args(["-9", &pid.to_string()])
            .output();
    }
}

/// The default menu has no Settings, and its Help menu is empty on macOS.
#[cfg(target_os = "macos")]
fn app_menu(app: &tauri::AppHandle) -> tauri::Result<Menu<tauri::Wry>> {
    let menu = Menu::default(app)?;
    if let Some(app_items) = menu.items()?.first().and_then(|item| item.as_submenu()) {
        // The first entry is About.
        app_items.insert_items(
            &[
                &PredefinedMenuItem::separator(app)?,
                &MenuItem::with_id(app, "settings", "Settings…", true, Some("Cmd+,"))?,
            ],
            1,
        )?;
    }
    if let Some(item) = menu.get(HELP_SUBMENU_ID) {
        if let Some(help) = item.as_submenu() {
            help.append(&MenuItem::with_id(
                app,
                "website",
                "Syncy on GitHub",
                true,
                None::<&str>,
            )?)?;
        }
    }
    Ok(menu)
}

#[cfg(target_os = "macos")]
fn on_app_menu(app: &tauri::AppHandle, id: &str) {
    match id {
        "settings" => {
            show_main(app);
            // App.tsx opens the screen.
            let _ = app.emit("open-settings", ());
        }
        "website" => {
            let _ = app.opener().open_url(WEBSITE, None::<&str>);
        }
        _ => {}
    }
}

fn build_tray(app: &tauri::AppHandle) -> Result<(), Box<dyn std::error::Error>> {
    let open = MenuItem::with_id(app, "open", "Open Syncy", true, None::<&str>)?;
    let sep = PredefinedMenuItem::separator(app)?;
    let quit = MenuItem::with_id(app, "quit", "Quit Syncy", true, None::<&str>)?;
    let menu = Menu::with_items(app, &[&open, &sep, &quit])?;

    // The macOS menu bar wants a one-colour picture that it can tint itself.
    #[cfg(target_os = "macos")]
    let tray = TrayIconBuilder::with_id("main")
        .icon(tauri::image::Image::from_bytes(include_bytes!(
            "../icons/tray-template.png"
        ))?)
        .icon_as_template(true);
    #[cfg(not(target_os = "macos"))]
    let tray = TrayIconBuilder::with_id("main").icon(app.default_window_icon().unwrap().clone());

    tray.tooltip("Syncy")
        .menu(&menu)
        .show_menu_on_left_click(false)
        .on_menu_event(|app, event| match event.id.as_ref() {
            "open" => show_main(app),
            "quit" => app.exit(0),
            _ => {}
        })
        .on_tray_icon_event(|tray, event| {
            if let TrayIconEvent::Click {
                button: MouseButton::Left,
                button_state: MouseButtonState::Up,
                ..
            } = event
            {
                show_main(tray.app_handle());
            }
        })
        .build(app)?;
    Ok(())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    let mut builder = tauri::Builder::default();
    #[cfg(desktop)]
    {
        builder = builder.plugin(tauri_plugin_single_instance::init(|app, _args, _cwd| {
            show_main(app);
        }));
    }
    #[cfg(target_os = "macos")]
    {
        builder = builder
            .menu(app_menu)
            .on_menu_event(|app, event| on_app_menu(app, event.id.as_ref()));
    }
    let app = builder
        .manage(WindowState::default())
        .plugin(tauri_plugin_http::init())
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_shell::init())
        .plugin(tauri_plugin_opener::init())
        .plugin(tauri_plugin_autostart::init(
            MacosLauncher::LaunchAgent,
            Some(vec![]),
        ))
        .setup(|app| {
            spawn_engine(app.handle())?;
            build_tray(app.handle())?;
            if let Some(window) = app.get_webview_window("main") {
                if let Ok(theme) = window.theme() {
                    let _ = window.set_background_color(Some(chrome_color(theme)));
                }
            }
            let handle = app.handle().clone();
            std::thread::spawn(move || {
                std::thread::sleep(SHOW_FALLBACK);
                show_once(&handle);
            });
            Ok(())
        })
        .on_window_event(|window, event| match event {
            WindowEvent::CloseRequested { api, .. } => {
                hide_window(window);
                api.prevent_close();
            }
            WindowEvent::ThemeChanged(theme) => {
                let _ = window.set_background_color(Some(chrome_color(*theme)));
            }
            _ => {}
        })
        .invoke_handler(tauri::generate_handler![
            app_version,
            daemon_info,
            set_appearance
        ])
        .build(tauri::generate_context!())
        .expect("error while building tauri application");

    app.run(|_app, _event| {
        // A click on the Dock icon brings a closed window back.
        #[cfg(target_os = "macos")]
        if let tauri::RunEvent::Reopen { .. } = _event {
            show_main(_app);
        }
    });
}
