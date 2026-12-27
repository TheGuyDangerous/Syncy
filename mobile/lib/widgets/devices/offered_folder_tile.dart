import 'package:material_ui/material_ui.dart';

import '../../controllers/folder_actions.dart';
import '../../controllers/sync_controller.dart';
import '../../models/folder.dart';
import '../../screens/folders/pick_folder.dart';
import '../../utils/run_action.dart';
import '../item_row.dart';

class OfferedFolderTile extends StatelessWidget {
  final SyncController sync;
  final Folder folder;
  final bool isHere;

  const OfferedFolderTile({
    super.key,
    required this.sync,
    required this.folder,
    required this.isHere,
  });

  Future<void> _add(BuildContext context) async {
    final title = 'Choose a place for ${folder.label}';
    final path = await pickFolder(context, title);
    if (path == null || !context.mounted) return;
    await runAction(context, () async {
      await sync.addFolder(path, offered: folder);
      return 'Added ${folder.label}.';
    });
  }

  @override
  Widget build(BuildContext context) {
    return ItemRow(
      title: folder.label,
      detail: isHere ? 'Synced on this phone' : '',
      trailing: isHere
          ? null
          : FilledButton.tonal(
              onPressed: () => _add(context),
              child: const Text('Add'),
            ),
    );
  }
}
