import 'package:material_ui/material_ui.dart';

import '../../services/phone.dart';
import '../brand_button.dart';
import '../empty_state.dart';

class FileAccessNeeded extends StatelessWidget {
  const FileAccessNeeded({super.key});

  @override
  Widget build(BuildContext context) {
    return const Scaffold(
      body: EmptyState(
        icon: Icons.folder_rounded,
        title: 'Let Syncy open your files',
        message:
            'Syncy needs access to all files to sync the folders you choose. '
            'It only reads and changes these folders, and sends them only to '
            'devices you have accepted.',
        action: BrandButton(
          label: 'Allow access',
          onPressed: Phone.askFileAccess,
        ),
      ),
    );
  }
}
