import 'package:material_ui/material_ui.dart';

import '../../services/phone.dart';

class InviteDialog extends StatefulWidget {
  final String code;

  const InviteDialog({super.key, required this.code});

  @override
  State<InviteDialog> createState() => _InviteDialogState();
}

class _InviteDialogState extends State<InviteDialog> {
  late final _picture = Phone.drawCode(widget.code);

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Scan this on the other phone'),
      content: AspectRatio(
        aspectRatio: 1,
        child: FutureBuilder(
          future: _picture,
          builder: (context, snapshot) {
            if (snapshot.hasError) {
              return const Center(child: Text('The code cannot be drawn.'));
            }
            if (!snapshot.hasData) return const SizedBox.shrink();
            return Image.memory(
              snapshot.data!,
              semanticLabel: 'QR code with the invite code of this phone',
            );
          },
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Close'),
        ),
      ],
    );
  }
}
