import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../models/device.dart';
import '../../widgets/devices/offered_folders_card.dart';
import '../../widgets/devices/remove_device_button.dart';
import '../../widgets/page_body.dart';

class DeviceScreen extends StatelessWidget {
  final SyncController sync;
  final Device device;

  const DeviceScreen({super.key, required this.sync, required this.device});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(),
      body: ListenableBuilder(
        listenable: sync,
        builder: (context, _) => PageBody(
          title: device.name,
          subtitle: 'Device ${shortId(device.id)}',
          children: [
            if (device.trusted) OfferedFoldersCard(sync: sync, device: device),
            RemoveDeviceButton(sync: sync, device: device),
          ],
        ),
      ),
    );
  }
}
