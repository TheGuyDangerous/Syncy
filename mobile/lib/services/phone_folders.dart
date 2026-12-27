import 'dart:io';

import '../utils/format.dart';

List<String> foldersIn(String path) {
  final names = [
    for (final entry in Directory(path).listSync(followLinks: false))
      if (entry is Directory) baseName(entry.path),
  ].where((name) => !name.startsWith('.'));
  return names.toList()
    ..sort((a, b) => a.toLowerCase().compareTo(b.toLowerCase()));
}

String createFolder(String parent, String name) {
  final path = '$parent/$name';
  Directory(path).createSync();
  return path;
}

bool isFolderName(String name) {
  return name.isNotEmpty &&
      !name.startsWith('.') &&
      !name.contains(RegExp(r'[/\\:*?"<>|]'));
}
