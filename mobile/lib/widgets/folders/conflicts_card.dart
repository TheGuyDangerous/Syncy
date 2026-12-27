import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../theme/sync_status.dart';
import '../../theme/syncy_text.dart';
import '../item_row.dart';
import '../section_card.dart';
import '../status_dot.dart';

class ConflictsCard extends StatelessWidget {
  final SyncController sync;

  const ConflictsCard({super.key, required this.sync});

  String _folderName(String id) {
    final folder = sync.folders.where((folder) => folder.id == id).firstOrNull;
    return folder?.label ?? id;
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Changed on two devices',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Syncy kept both versions. These are the copies next to your files.',
            style: SyncyText.muted,
          ),
          for (final conflict in sync.conflicts)
            ItemRow(
              title: conflict.path,
              detail: _folderName(conflict.folderId),
              leading: const StatusDot(SyncStatus.error),
            ),
        ],
      ),
    );
  }
}
