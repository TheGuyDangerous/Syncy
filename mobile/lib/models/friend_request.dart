import 'device.dart';

class FriendRequest {
  final String fromId;
  final String name;

  const FriendRequest({required this.fromId, required this.name});

  factory FriendRequest.fromJson(Map<String, dynamic> json) {
    final id = json['from_id'] as String;
    final name = json['name'] as String? ?? '';
    return FriendRequest(fromId: id, name: name.isEmpty ? shortId(id) : name);
  }
}
