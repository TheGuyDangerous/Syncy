import 'package:material_ui/material_ui.dart';

import '../../services/phone.dart';
import 'folder_picker_screen.dart';

Future<String?> pickFolder(BuildContext context, String title) async {
  final root = await Phone.storageFolder();
  if (!context.mounted) return null;
  return Navigator.push<String>(
    context,
    MaterialPageRoute(
      builder: (_) => FolderPickerScreen(title: title, root: root),
    ),
  );
}
