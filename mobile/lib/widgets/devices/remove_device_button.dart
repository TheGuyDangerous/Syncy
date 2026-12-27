import 'package:material_ui/material_ui.dart';

import '../../controllers/device_actions.dart';
import '../../controllers/sync_controller.dart';
import '../../models/device.dart';
import '../../utils/run_action.dart';
import '../confirm_dialog.dart';

class RemoveDeviceButton extends StatelessWidget {
  final SyncController sync;
  final Device device;

  const RemoveDeviceButton({
    super.key,
    required this.sync,
    required this.device,
  });

  Future<void> _remove(BuildContext context) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (_) => ConfirmDialog(
        title: 'Remove ${device.name}?',
        message: 'Syncing with it stops. The files stay on both devices.',
        action: 'Remove',
      ),
    );
    if (confirmed != true || !context.mounted) return;
    final removed = await runAction(context, () async {
      await sync.removeDevice(device);
      return 'Removed ${device.name}.';
    });
    if (removed && context.mounted) Navigator.pop(context);
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return TextButton(
      style: TextButton.styleFrom(foregroundColor: theme.colorScheme.error),
      onPressed: () => _remove(context),
      child: const Text('Remove this device'),
    );
  }
}
