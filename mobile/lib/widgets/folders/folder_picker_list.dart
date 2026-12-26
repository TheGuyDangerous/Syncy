import 'package:material_ui/material_ui.dart';

import '../../theme/syncy_colors.dart';
import '../../theme/syncy_text.dart';

class FolderPickerList extends StatelessWidget {
  final List<String> folders;
  final String? error;
  final ValueChanged<String> onOpen;

  const FolderPickerList({
    super.key,
    required this.folders,
    required this.error,
    required this.onOpen,
  });

  @override
  Widget build(BuildContext context) {
    if (folders.isEmpty) {
      return Center(
        child: Text(error ?? 'No folders in here', style: SyncyText.muted),
      );
    }
    return ListView(
      children: [
        for (final name in folders)
          ListTile(
            leading: const Icon(
              Icons.folder_rounded,
              color: SyncyColors.accent,
            ),
            title: Text(name),
            trailing: const Icon(Icons.chevron_right_rounded),
            onTap: () => onOpen(name),
          ),
      ],
    );
  }
}
