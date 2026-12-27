import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../models/device.dart';
import '../../screens/devices/device_screen.dart';
import '../item_row.dart';
import 'device_pill.dart';

class DeviceTile extends StatelessWidget {
  final SyncController sync;
  final Device device;

  const DeviceTile({super.key, required this.sync, required this.device});

  @override
  Widget build(BuildContext context) {
    return ItemRow(
      title: device.name,
      detail: 'Device ${shortId(device.id)}',
      trailing: DevicePill(device: device, status: sync.status),
      onTap: () => Navigator.push(
        context,
        MaterialPageRoute<void>(
          builder: (_) => DeviceScreen(sync: sync, device: device),
        ),
      ),
    );
  }
}
