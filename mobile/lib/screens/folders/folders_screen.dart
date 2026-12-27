import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../utils/format.dart';
import '../../widgets/folders/add_folder_button.dart';
import '../../widgets/folders/conflicts_card.dart';
import '../../widgets/folders/folders_card.dart';
import '../../widgets/notice.dart';
import '../../widgets/page_body.dart';

class FoldersScreen extends StatelessWidget {
  final SyncController sync;

  const FoldersScreen({super.key, required this.sync});

  @override
  Widget build(BuildContext context) {
    final portError = sync.status?.portError ?? '';

    return PageBody(
      title: 'Folders',
      subtitle: 'Synced while Syncy is open',
      children: [
        if (sync.error != null) Notice(sync.error!),
        if (portError.isNotEmpty)
          Notice('Sync is stopped. ${plainReason(portError)}'),
        FoldersCard(sync: sync),
        AddFolderButton(sync: sync),
        if (sync.conflicts.isNotEmpty) ConflictsCard(sync: sync),
      ],
    );
  }
}
