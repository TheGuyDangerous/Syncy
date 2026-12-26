use tauri::{AppHandle, Runtime};

#[tauri::command]
pub fn app_version<R: Runtime>(app: AppHandle<R>) -> String {
    app.package_info().version.to_string()
}

#[cfg(test)]
mod tests {
    use super::app_version;
    use tauri::test::{mock_builder, mock_context, noop_assets};

    #[test]
    fn shows_the_version_of_the_bundle() {
        let mut context = mock_context(noop_assets());
        context.package_info_mut().version = "7.8.9-alpha".parse().unwrap();
        let app = mock_builder().build(context).unwrap();
        assert_eq!(app_version(app.handle().clone()), "7.8.9-alpha");
    }
}
