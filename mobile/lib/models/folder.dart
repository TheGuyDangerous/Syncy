class Folder {
  final String id;
  final String label;
  final String path;
  final bool paused;

  const Folder({
    required this.id,
    required this.label,
    this.path = '',
    this.paused = false,
  });

  factory Folder.fromJson(Map<String, dynamic> json) {
    final id = json['id'] as String;
    final label = json['label'] as String? ?? '';
    return Folder(
      id: id,
      label: label.isEmpty ? id : label,
      path: json['path'] as String? ?? '',
      paused: json['paused'] as bool? ?? false,
    );
  }
}
