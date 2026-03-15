import 'package:flutter/foundation.dart' show kIsWeb;

class AppConfig {
  static String get serverUrl {
    if (kIsWeb) {
      // In web, connect to the same host
      return Uri.base.host == 'localhost'
          ? 'ws://localhost:8080/ws'
          : 'wss://${Uri.base.host}/ws';
    }
    // For mobile/desktop development
    return 'ws://localhost:8080/ws';
  }

  static const int boardRows = 9;
  static const int boardCols = 6;
}
