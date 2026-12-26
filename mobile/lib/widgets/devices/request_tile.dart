import 'package:material_ui/material_ui.dart';

import '../../models/device.dart';
import '../../models/friend_request.dart';
import '../item_row.dart';

class RequestTile extends StatelessWidget {
  final FriendRequest request;
  final VoidCallback onAccept;
  final VoidCallback onIgnore;

  const RequestTile({
    super.key,
    required this.request,
    required this.onAccept,
    required this.onIgnore,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.end,
      children: [
        ItemRow(
          title: request.name,
          detail: 'Device ${shortId(request.fromId)}',
        ),
        Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextButton(onPressed: onIgnore, child: const Text('Ignore')),
            const SizedBox(width: 8),
            FilledButton(onPressed: onAccept, child: const Text('Accept')),
          ],
        ),
      ],
    );
  }
}
