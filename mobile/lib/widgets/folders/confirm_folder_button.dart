import 'package:material_ui/material_ui.dart';

import '../../controllers/folder_actions.dart';
import '../../controllers/sync_controller.dart';
import '../../models/folder.dart';
import '../../utils/run_action.dart';

class ConfirmFolderButton extends StatelessWidget {
  final SyncController sync;
  final Folder folder;

  const ConfirmFolderButton({
    super.key,
    required this.sync,
    required this.folder,
  });

  Future<void> _confirm(BuildContext context) {
    return runAction(context, () async {
      await sync.confirmFolder(folder);
      return 'Syncy goes on with ${folder.label}.';
    });
  }

  @override
  Widget build(BuildContext context) {
    return TextButton(
      onPressed: () => _confirm(context),
      child: const Text('This is the right folder'),
    );
  }
}
