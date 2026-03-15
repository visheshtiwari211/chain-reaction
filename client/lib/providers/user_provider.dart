import 'package:flutter_riverpod/flutter_riverpod.dart';

final usernameProvider = StateProvider<String>((ref) => '');
final playerIdProvider = StateProvider<int>((ref) => -1);
