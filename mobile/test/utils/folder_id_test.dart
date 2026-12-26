import 'package:flutter_test/flutter_test.dart';
import 'package:syncy/models/folder.dart';
import 'package:syncy/utils/folder_id.dart';

void main() {
  test('a new folder never takes the id of another one', () {
    const folders = [
      Folder(id: 'camera', label: 'Camera'),
      Folder(id: 'camera-2', label: 'Camera'),
    ];
    expect(newFolderId('Camera', folders), 'camera-3');
    expect(newFolderId('My Notes!', folders), 'my-notes');
    expect(newFolderId('写真', folders), 'folder');
  });
}
