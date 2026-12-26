use std::sync::Mutex;

use tauri::WebviewWindow;
use windows::core::{w, PCWSTR};
use windows::Win32::Foundation::{COLORREF, HINSTANCE, HWND, RECT};
use windows::Win32::System::LibraryLoader::GetModuleHandleW;
use windows::Win32::UI::WindowsAndMessaging::{
    CreateWindowExW, GetClientRect, RegisterClassW, SetLayeredWindowAttributes, SetWindowPos,
    HWND_TOP, LWA_ALPHA, SWP_NOACTIVATE, WNDCLASSW, WS_CHILD, WS_CLIPSIBLINGS, WS_EX_LAYERED,
    WS_EX_NOREDIRECTIONBITMAP, WS_VISIBLE,
};

use super::{input, Place};

const CLASS: PCWSTR = w!("SyncyMaximizeButton");

#[derive(Default)]
pub struct Overlay(Mutex<Option<(isize, Place)>>);

impl Overlay {
    pub fn place(&self, window: &WebviewWindow, place: Place) {
        let Ok(parent) = window.hwnd() else { return };
        let mut slot = self.0.lock().unwrap();
        let child = match *slot {
            Some((child, _)) => HWND(child as _),
            None => match create(parent) {
                Ok(child) => {
                    input::attach(window);
                    child
                }
                Err(_) => return,
            },
        };
        *slot = Some((child.0 as isize, place));
        drop(slot);
        put(parent, child, place);
    }

    pub fn follow(&self, window: &WebviewWindow) {
        let known = *self.0.lock().unwrap();
        if let (Some((child, place)), Ok(parent)) = (known, window.hwnd()) {
            put(parent, HWND(child as _), place);
        }
    }
}

fn create(parent: HWND) -> windows::core::Result<HWND> {
    unsafe {
        let instance = HINSTANCE(GetModuleHandleW(None)?.0);
        RegisterClassW(&WNDCLASSW {
            lpfnWndProc: Some(input::on_message),
            hInstance: instance,
            lpszClassName: CLASS,
            ..Default::default()
        });
        let child = CreateWindowExW(
            WS_EX_LAYERED | WS_EX_NOREDIRECTIONBITMAP,
            CLASS,
            None,
            WS_CHILD | WS_VISIBLE | WS_CLIPSIBLINGS,
            0,
            0,
            0,
            0,
            Some(parent),
            None,
            Some(instance),
            None,
        )?;
        SetLayeredWindowAttributes(child, COLORREF(0), 255, LWA_ALPHA)?;
        Ok(child)
    }
}

fn put(parent: HWND, child: HWND, place: Place) {
    unsafe {
        let mut area = RECT::default();
        if GetClientRect(parent, &mut area).is_err() {
            return;
        }
        let _ = SetWindowPos(
            child,
            Some(HWND_TOP),
            area.right - place.right - place.width,
            place.top,
            place.width,
            place.height,
            SWP_NOACTIVATE,
        );
    }
}
