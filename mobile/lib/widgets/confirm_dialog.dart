import 'package:material_ui/material_ui.dart';

class ConfirmDialog extends StatelessWidget {
  final String title;
  final String message;
  final String action;

  const ConfirmDialog({
    super.key,
    required this.title,
    required this.message,
    required this.action,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return AlertDialog(
      title: Text(title),
      content: Text(message),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context, false),
          child: const Text('Cancel'),
        ),
        TextButton(
          onPressed: () => Navigator.pop(context, true),
          style: TextButton.styleFrom(foregroundColor: theme.colorScheme.error),
          child: Text(action),
        ),
      ],
    );
  }
}
