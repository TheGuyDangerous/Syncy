class FolderSync {
  final String folderId;
  final String deviceId;
  final String state;
  final DateTime? lastSuccess;
  final int filesLeft;
  final int bytesLeft;
  final String waitingFor;
  final String lastError;

  const FolderSync({
    required this.folderId,
    required this.deviceId,
    required this.state,
    this.lastSuccess,
    this.filesLeft = 0,
    this.bytesLeft = 0,
    this.waitingFor = '',
    this.lastError = '',
  });

  factory FolderSync.fromJson(Map<String, dynamic> json) {
    return FolderSync(
      folderId: json['folder_id'] as String,
      deviceId: json['device_id'] as String? ?? '',
      state: json['state'] as String,
      lastSuccess: DateTime.tryParse(json['last_success'] as String? ?? ''),
      filesLeft: json['files_left'] as int? ?? 0,
      bytesLeft: json['bytes_left'] as int? ?? 0,
      waitingFor: json['waiting_for'] as String? ?? '',
      lastError: json['last_error'] as String? ?? '',
    );
  }

  bool get isComparing => state == 'syncing' && filesLeft == 0;

  bool get hasResult => state != 'idle' || lastError.isNotEmpty;

  bool continues(FolderSync earlier) {
    return earlier.hasResult &&
        folderId == earlier.folderId &&
        deviceId == earlier.deviceId;
  }
}
