import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../models/room.dart';

final roomStateProvider = StateProvider<RoomState?>((ref) => null);
final roomCodeProvider = StateProvider<String>((ref) => '');
