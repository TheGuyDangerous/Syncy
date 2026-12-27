import 'dart:async';

import 'package:flutter/foundation.dart';

import '../models/conflict.dart';
import '../models/device.dart';
import '../models/engine_status.dart';
import '../models/folder.dart';
import '../models/friend_request.dart';
import '../services/engine_client.dart';

class SyncController with ChangeNotifier {
  final EngineClient engine;

  EngineStatus? _status;
  List<Folder> _folders = const [];
  List<Device> _devices = const [];
  List<FriendRequest> _requests = const [];
  List<Conflict> _conflicts = const [];
  String? _error;
  Timer? _timer;
  Future<void> _last = Future.value();
  bool _isLoading = false;
  bool _isDisposed = false;

  SyncController(this.engine);

  EngineStatus? get status => _status;
  List<Folder> get folders => _folders;
  List<Device> get devices => _devices;
  List<FriendRequest> get requests => _requests;
  List<Conflict> get conflicts => _conflicts;
  String? get error => _error;

  void watch() {
    _timer ??= Timer.periodic(const Duration(seconds: 2), (_) {
      if (!_isLoading) refresh();
    });
    refresh();
  }

  void rest() {
    _timer?.cancel();
    _timer = null;
  }

  Future<void> refresh() => _last = _last.then((_) => _refresh());

  Future<void> _refresh() async {
    _isLoading = true;
    try {
      await _load();
      _error = null;
    } catch (e) {
      _error = '$e';
    }
    _isLoading = false;
    if (!_isDisposed) notifyListeners();
  }

  Future<void> _load() async {
    final status = EngineStatus.fromJson(await engine.object('/status'));
    _folders = await engine.list('/folders', Folder.fromJson);
    _devices = await engine.list('/devices', Device.fromJson);
    _requests = await engine.list('/friend-requests', FriendRequest.fromJson);
    if (_status == null || _newestSync(status) != _newestSync(_status!)) {
      _conflicts = await engine.list('/conflicts', Conflict.fromJson);
    }
    _status = status.after(_status);
  }

  @override
  void dispose() {
    _isDisposed = true;
    rest();
    engine.close();
    super.dispose();
  }
}

DateTime? _newestSync(EngineStatus status) {
  final times = [for (final sync in status.syncs) ?sync.lastSuccess]..sort();
  return times.lastOrNull;
}
