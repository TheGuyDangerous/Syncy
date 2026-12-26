import 'package:material_ui/material_ui.dart';

import '../../services/phone_folders.dart';

class FolderNameDialog extends StatefulWidget {
  const FolderNameDialog({super.key});

  @override
  State<FolderNameDialog> createState() => _FolderNameDialogState();
}

class _FolderNameDialogState extends State<FolderNameDialog> {
  final TextEditingController _name = TextEditingController();

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final name = _name.text.trim();

    return AlertDialog(
      title: const Text('New folder'),
      content: TextField(
        controller: _name,
        autofocus: true,
        decoration: const InputDecoration(labelText: 'Name'),
        onChanged: (_) => setState(() {}),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        TextButton(
          onPressed: isFolderName(name)
              ? () => Navigator.pop(context, name)
              : null,
          child: const Text('Create'),
        ),
      ],
    );
  }
}
