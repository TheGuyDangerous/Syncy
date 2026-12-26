use windows::Win32::UI::WindowsAndMessaging::{
    EnableMenuItem, GetSystemMenu, MF_ENABLED, MF_GRAYED, SC_MAXIMIZE, SC_MOVE, SC_RESTORE, SC_SIZE,
};

pub fn refresh(window: &tauri::Window) {
    let (Ok(hwnd), Ok(maximized)) = (window.hwnd(), window.is_maximized()) else {
        return;
    };
    let items = [
        (SC_RESTORE, maximized),
        (SC_MOVE, !maximized),
        (SC_SIZE, !maximized),
        (SC_MAXIMIZE, !maximized),
    ];
    unsafe {
        let menu = GetSystemMenu(hwnd, false);
        for (item, usable) in items {
            let state = if usable { MF_ENABLED } else { MF_GRAYED };
            let _ = EnableMenuItem(menu, item, state);
        }
    }
}
