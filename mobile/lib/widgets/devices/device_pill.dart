import 'package:material_ui/material_ui.dart';

import '../../models/device.dart';
import '../../models/engine_status.dart';
import '../../theme/sync_status.dart';
import '../status_pill.dart';

class DevicePill extends StatelessWidget {
  final Device device;
  final EngineStatus? status;

  const DevicePill({super.key, required this.device, required this.status});

  @override
  Widget build(BuildContext context) {
    if (!device.trusted) return const StatusPill(SyncStatus.pending, 'Invited');
    if (status?.isOnline(device.id) ?? false) {
      return const StatusPill(SyncStatus.synced, 'Online');
    }
    return const StatusPill(SyncStatus.paused, 'Away');
  }
}
