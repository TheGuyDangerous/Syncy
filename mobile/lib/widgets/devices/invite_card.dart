import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../controllers/device_actions.dart';
import '../../controllers/sync_controller.dart';
import '../../theme/syncy_text.dart';
import '../../utils/run_action.dart';
import '../section_card.dart';
import 'invite_dialog.dart';

class InviteCard extends StatelessWidget {
  final SyncController sync;

  const InviteCard({super.key, required this.sync});

  Future<void> _copy(BuildContext context) {
    return runAction(context, () async {
      await Clipboard.setData(ClipboardData(text: await sync.inviteCode()));
      return 'Invite code copied.';
    });
  }

  Future<void> _show(BuildContext context) {
    return runAction(context, () async {
      final code = await sync.inviteCode();
      if (!context.mounted) return null;
      await showDialog<void>(
        context: context,
        builder: (_) => InviteDialog(code: code),
      );
      return null;
    });
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Invite code of this phone',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Add it on the other device. You then accept the request here.',
            style: SyncyText.muted,
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 8,
            children: [
              FilledButton.tonal(
                onPressed: () => _copy(context),
                child: const Text('Copy code'),
              ),
              FilledButton.tonal(
                onPressed: () => _show(context),
                child: const Text('Show QR code'),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
