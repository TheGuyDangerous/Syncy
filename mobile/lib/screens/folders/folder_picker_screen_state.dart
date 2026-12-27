import 'dart:io';

import 'package:material_ui/material_ui.dart';

import '../../services/phone_folders.dart';
import '../../widgets/folders/folder_name_dialog.dart';
import '../../widgets/folders/folder_picker_list.dart';
import '../../widgets/folders/use_folder_bar.dart';
import 'folder_picker_screen.dart';

class FolderPickerScreenState extends State<FolderPickerScreen> {
  late String _path = widget.root;
  List<String> _folders = const [];
  String? _error;

  bool get _isAtRoot => _path == widget.root;

  @override
  void initState() {
    super.initState();
    _open(widget.root);
  }

  void _open(String path) {
    setState(() {
      _path = path;
      try {
        _folders = foldersIn(path);
        if (_isAtRoot) _folders.remove('Android');
        _error = null;
      } on FileSystemException {
        _folders = const [];
        _error = 'This folder cannot be opened.';
      }
    });
  }

  Future<void> _create() async {
    final name = await showDialog<String>(
      context: context,
      builder: (_) => const FolderNameDialog(),
    );
    if (name == null || !mounted) return;
    try {
      _open(createFolder(_path, name));
    } on FileSystemException {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('This folder cannot be created here.')),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: _isAtRoot,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) _open(Directory(_path).parent.path);
      },
      child: Scaffold(
        appBar: AppBar(
          title: Text(widget.title),
          actions: [
            IconButton(
              icon: const Icon(Icons.create_new_folder_outlined),
              tooltip: 'New folder',
              onPressed: _create,
            ),
          ],
        ),
        body: FolderPickerList(
          folders: _folders,
          error: _error,
          onOpen: (name) => _open('$_path/$name'),
        ),
        bottomNavigationBar: UseFolderBar(
          path: _isAtRoot || _error != null ? null : _path,
          onUse: () => Navigator.pop(context, _path),
        ),
      ),
    );
  }
}
