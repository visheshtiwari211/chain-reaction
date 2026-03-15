import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../config.dart';
import '../services/ws_service.dart';

final wsServiceProvider = Provider<WsService>((ref) {
  final service = WsService(AppConfig.serverUrl);
  ref.onDispose(() => service.dispose());
  return service;
});
