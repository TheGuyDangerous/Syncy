import 'package:material_ui/material_ui.dart';

import 'folder_picker_screen_state.dart';

class FolderPickerScreen extends StatefulWidget {
  final String title;
  final String root;

  const FolderPickerScreen({
    super.key,
    required this.title,
    required this.root,
  });

  @override
  State<FolderPickerScreen> createState() => FolderPickerScreenState();
}
