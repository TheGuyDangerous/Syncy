use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::OnceLock;

use tauri::{Emitter, WebviewWindow};
use windows::Win32::Foundation::{HWND, LPARAM, LRESULT, WPARAM};
use windows::Win32::UI::Input::KeyboardAndMouse::{
    TrackMouseEvent, TME_LEAVE, TME_NONCLIENT, TRACKMOUSEEVENT,
};
use windows::Win32::UI::WindowsAndMessaging::{
    DefWindowProcW, HTMAXBUTTON, WM_NCHITTEST, WM_NCLBUTTONDBLCLK, WM_NCLBUTTONDOWN,
    WM_NCLBUTTONUP, WM_NCMOUSELEAVE, WM_NCMOUSEMOVE,
};

static WINDOW: OnceLock<WebviewWindow> = OnceLock::new();
static HOVERED: AtomicBool = AtomicBool::new(false);
static PRESSED: AtomicBool = AtomicBool::new(false);

pub fn attach(window: &WebviewWindow) {
    let _ = WINDOW.set(window.clone());
}

pub unsafe extern "system" fn on_message(
    hwnd: HWND,
    message: u32,
    wparam: WPARAM,
    lparam: LPARAM,
) -> LRESULT {
    match message {
        WM_NCHITTEST => return LRESULT(HTMAXBUTTON as _),
        WM_NCLBUTTONDOWN | WM_NCLBUTTONDBLCLK => {
            press();
            return LRESULT(0);
        }
        WM_NCLBUTTONUP => {
            release();
            return LRESULT(0);
        }
        WM_NCMOUSEMOVE => enter(hwnd),
        WM_NCMOUSELEAVE => leave(),
        _ => {}
    }
    DefWindowProcW(hwnd, message, wparam, lparam)
}

fn show(state: &str) {
    if let Some(window) = WINDOW.get() {
        let _ = window.emit("maximize-button", state);
    }
}

fn enter(hwnd: HWND) {
    if HOVERED.swap(true, Ordering::Relaxed) {
        return;
    }
    let mut track = TRACKMOUSEEVENT {
        cbSize: std::mem::size_of::<TRACKMOUSEEVENT>() as u32,
        dwFlags: TME_LEAVE | TME_NONCLIENT,
        hwndTrack: hwnd,
        dwHoverTime: 0,
    };
    let _ = unsafe { TrackMouseEvent(&mut track) };
    show("hover");
}

fn leave() {
    HOVERED.store(false, Ordering::Relaxed);
    PRESSED.store(false, Ordering::Relaxed);
    show("");
}

fn press() {
    PRESSED.store(true, Ordering::Relaxed);
    show("pressed");
}

fn release() {
    if !PRESSED.swap(false, Ordering::Relaxed) {
        return;
    }
    show("hover");
    if let Some(window) = WINDOW.get() {
        let _ = if window.is_maximized().unwrap_or(false) {
            window.unmaximize()
        } else {
            window.maximize()
        };
    }
}
