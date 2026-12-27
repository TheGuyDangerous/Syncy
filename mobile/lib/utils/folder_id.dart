import '../models/folder.dart';

String newFolderId(String name, List<Folder> folders) {
  final taken = folders.map((folder) => folder.id).toSet();
  final plain = name
      .toLowerCase()
      .replaceAll(RegExp('[^a-z0-9]+'), '-')
      .replaceAll(RegExp(r'^-+|-+$'), '');
  final base = plain.isEmpty ? 'folder' : plain;
  if (!taken.contains(base)) return base;
  var number = 2;
  while (taken.contains('$base-$number')) {
    number++;
  }
  return '$base-$number';
}
