use std::sync::atomic::{AtomicBool, Ordering};

use tauri::{Manager, Webview, Window};

static HIDDEN: AtomicBool = AtomicBool::new(false);

pub fn set_hidden(window: &Window, hidden: bool) {
    if HIDDEN.swap(hidden, Ordering::SeqCst) == hidden {
        return;
    }
    if let Some(webview_window) = window.get_webview_window(window.label()) {
        let page: &Webview = webview_window.as_ref();
        let _ = if hidden { page.hide() } else { page.show() };
    }
}

pub fn follow_minimize(window: &Window) {
    if window.is_visible().unwrap_or(false) {
        set_hidden(window, window.is_minimized().unwrap_or(false));
    }
}
