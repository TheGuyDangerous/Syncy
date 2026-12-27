class Device {
  final String id;
  final String name;
  final bool trusted;

  const Device({required this.id, required this.name, required this.trusted});

  factory Device.fromJson(Map<String, dynamic> json) {
    final id = json['id'] as String;
    final name = json['name'] as String? ?? '';
    return Device(
      id: id,
      name: name.isEmpty ? shortId(id) : name,
      trusted: json['trusted'] as bool? ?? false,
    );
  }
}

String shortId(String id) => id.length > 7 ? id.substring(0, 7) : id;
