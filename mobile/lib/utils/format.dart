String count(int number, String word) {
  return number == 1 ? '1 $word' : '$number ${word}s';
}

String formatBytes(int bytes) {
  if (bytes < 1024) return '$bytes B';
  const units = ['KB', 'MB', 'GB', 'TB'];
  var value = bytes / 1024;
  var unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit++;
  }
  return '${value.toStringAsFixed(value < 100 ? 1 : 0)} ${units[unit]}';
}

String timeAgo(DateTime time) {
  final passed = DateTime.now().difference(time);
  if (passed.inMinutes < 1) return 'just now';
  if (passed.inHours < 1) return '${count(passed.inMinutes, 'minute')} ago';
  if (passed.inDays < 1) return '${count(passed.inHours, 'hour')} ago';
  return '${count(passed.inDays, 'day')} ago';
}

String baseName(String path) => path.split('/').last;

String plainReason(String error) {
  final text = error.replaceFirst(RegExp('^[a-z]+: '), '');
  return '${text[0].toUpperCase()}${text.substring(1)}.';
}
