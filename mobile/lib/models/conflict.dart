class Conflict {
  final String folderId;
  final String path;

  const Conflict({required this.folderId, required this.path});

  factory Conflict.fromJson(Map<String, dynamic> json) {
    return Conflict(
      folderId: json['folder_id'] as String,
      path: json['path'] as String,
    );
  }
}
