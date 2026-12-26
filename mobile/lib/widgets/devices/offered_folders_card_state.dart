import 'package:material_ui/material_ui.dart';

import '../../controllers/device_actions.dart';
import '../../models/folder.dart';
import '../../services/engine_client.dart';
import '../../theme/syncy_text.dart';
import '../section_card.dart';
import 'offered_folder_tile.dart';
import 'offered_folders_card.dart';

class OfferedFoldersCardState extends State<OfferedFoldersCard> {
  List<Folder> _offered = const [];
  String? _note = 'Asking the other device…';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    String? note;
    try {
      _offered = await widget.sync.offeredFolders(widget.device);
      if (_offered.isEmpty) note = 'It does not share a folder yet.';
    } on EngineException catch (e) {
      note = e.message;
    }
    if (mounted) setState(() => _note = note);
  }

  bool _isHere(Folder offered) {
    return widget.sync.folders.any((folder) => folder.id == offered.id);
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Folders on this device',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (_note != null) Text(_note!, style: SyncyText.muted),
          for (final folder in _offered)
            OfferedFolderTile(
              sync: widget.sync,
              folder: folder,
              isHere: _isHere(folder),
            ),
          TextButton(onPressed: _load, child: const Text('Ask again')),
        ],
      ),
    );
  }
}
