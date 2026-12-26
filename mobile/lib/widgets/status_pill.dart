import 'package:material_ui/material_ui.dart';

import '../theme/sync_status.dart';
import 'status_dot.dart';

class StatusPill extends StatelessWidget {
  final SyncStatus status;
  final String label;

  const StatusPill(this.status, this.label, {super.key});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
      decoration: BoxDecoration(
        color: status.color.withValues(alpha: 0.16),
        borderRadius: BorderRadius.circular(30),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          StatusDot(status),
          const SizedBox(width: 7),
          Text(
            label,
            style: TextStyle(
              color: status.color,
              fontSize: 12,
              fontWeight: FontWeight.w600,
            ),
          ),
        ],
      ),
    );
  }
}
