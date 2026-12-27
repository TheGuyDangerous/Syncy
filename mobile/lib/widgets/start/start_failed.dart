import 'package:material_ui/material_ui.dart';

import '../brand_button.dart';
import '../empty_state.dart';

class StartFailed extends StatelessWidget {
  final String reason;
  final VoidCallback onRetry;

  const StartFailed({super.key, required this.reason, required this.onRetry});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: EmptyState(
        icon: Icons.error_outline_rounded,
        title: 'The sync engine did not start',
        message: reason,
        action: BrandButton(label: 'Try again', onPressed: onRetry),
      ),
    );
  }
}
