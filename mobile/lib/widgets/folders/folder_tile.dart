import 'package:material_ui/material_ui.dart';

import '../../controllers/folder_actions.dart';
import '../../controllers/sync_controller.dart';
import '../../models/folder.dart';
import '../../models/folder_state.dart';
import '../../utils/run_action.dart';
import '../confirm_dialog.dart';
import '../item_row.dart';
import '../status_pill.dart';
import 'confirm_folder_button.dart';

class FolderTile extends StatelessWidget {
  final SyncController sync;
  final Folder folder;

  const FolderTile({super.key, required this.sync, required this.folder});

  Future<void> _askToRemove(BuildContext context) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (_) => ConfirmDialog(
        title: 'Stop syncing ${folder.label}?',
        message: 'The files stay on this phone.',
        action: 'Stop syncing',
      ),
    );
    if (confirmed != true || !context.mounted) return;
    await runAction(context, () async {
      await sync.removeFolder(folder);
      return null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final state = FolderState.of(folder, sync.status?.syncs ?? const []);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        ItemRow(
          title: folder.label,
          detail: '${folder.path}\n${state.detail}'.trim(),
          trailing: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              StatusPill(state.status, state.label),
              IconButton(
                icon: const Icon(Icons.close_rounded),
                tooltip: 'Stop syncing ${folder.label}',
                onPressed: () => _askToRemove(context),
              ),
            ],
          ),
        ),
        if (state.isReplaced) ConfirmFolderButton(sync: sync, folder: folder),
      ],
    );
  }
}
