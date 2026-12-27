import 'package:material_ui/material_ui.dart';

import '../../controllers/folder_actions.dart';
import '../../controllers/sync_controller.dart';
import '../../screens/folders/pick_folder.dart';
import '../../utils/format.dart';
import '../../utils/run_action.dart';
import '../brand_button.dart';

class AddFolderButton extends StatelessWidget {
  final SyncController sync;

  const AddFolderButton({super.key, required this.sync});

  Future<void> _add(BuildContext context) async {
    final path = await pickFolder(context, 'Choose a folder to sync');
    if (path == null || !context.mounted) return;
    await runAction(context, () async {
      await sync.addFolder(path);
      return 'Added ${baseName(path)}. Your devices can take it now.';
    });
  }

  @override
  Widget build(BuildContext context) {
    return BrandButton(
      label: 'Choose a folder',
      icon: Icons.create_new_folder_rounded,
      onPressed: () => _add(context),
    );
  }
}
