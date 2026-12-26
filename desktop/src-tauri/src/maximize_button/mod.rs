mod input;
mod overlay;

use tauri::{Manager, State, WebviewWindow};

use overlay::Overlay;

#[derive(Clone, Copy, serde::Deserialize)]
pub struct Place {
    right: i32,
    top: i32,
    width: i32,
    height: i32,
}

#[tauri::command]
pub fn place_maximize_button(window: WebviewWindow, overlay: State<Overlay>, place: Place) {
    overlay.place(&window, place);
}

pub fn follow(window: &tauri::Window) {
    if let Some(webview) = window.get_webview_window(window.label()) {
        window.state::<Overlay>().follow(&webview);
    }
}

pub fn state() -> Overlay {
    Overlay::default()
}
