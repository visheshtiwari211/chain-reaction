import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../providers/ws_provider.dart';
import '../providers/user_provider.dart';
import '../providers/room_provider.dart';
import '../theme/colors.dart';

class LobbyScreen extends ConsumerStatefulWidget {
  const LobbyScreen({super.key});

  @override
  ConsumerState<LobbyScreen> createState() => _LobbyScreenState();
}

class _LobbyScreenState extends ConsumerState<LobbyScreen> {
  final _codeController = TextEditingController();
  bool _listening = false;

  @override
  void initState() {
    super.initState();
    _setupListener();
  }

  void _setupListener() {
    if (_listening) return;
    _listening = true;
    final ws = ref.read(wsServiceProvider);
    ws.messages.listen((msg) {
      if (!mounted) return;
      final type = msg['type'] as String?;
      final data = msg['data'] as Map<String, dynamic>? ?? {};

      switch (type) {
        case 'room_created':
          ref.read(roomCodeProvider.notifier).state = data['room_code'] as String;
          ref.read(playerIdProvider.notifier).state = data['player_id'] as int;
          context.go('/waiting');
          break;
        case 'room_joined':
          ref.read(roomCodeProvider.notifier).state = data['room_code'] as String;
          ref.read(playerIdProvider.notifier).state = data['player_id'] as int;
          context.go('/waiting');
          break;
        case 'error':
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text(data['message'] as String? ?? 'Error')),
          );
          break;
      }
    });
  }

  @override
  void dispose() {
    _codeController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final username = ref.watch(usernameProvider);

    return Scaffold(
      appBar: AppBar(title: Text('Welcome, $username')),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(32),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              ElevatedButton.icon(
                icon: const Icon(Icons.add),
                label: const Text('CREATE ROOM'),
                style: ElevatedButton.styleFrom(
                  backgroundColor: GameColors.playerColors[1],
                  foregroundColor: Colors.white,
                  minimumSize: const Size(260, 54),
                ),
                onPressed: () {
                  ref.read(wsServiceProvider).send('create_room');
                },
              ),
              const SizedBox(height: 32),
              const Text('- OR -', style: TextStyle(color: Colors.grey)),
              const SizedBox(height: 32),
              SizedBox(
                width: 260,
                child: TextField(
                  controller: _codeController,
                  textAlign: TextAlign.center,
                  textCapitalization: TextCapitalization.characters,
                  style: const TextStyle(
                    fontSize: 24,
                    letterSpacing: 8,
                    fontWeight: FontWeight.bold,
                  ),
                  decoration: const InputDecoration(hintText: 'ROOM CODE'),
                  onSubmitted: (_) => _joinRoom(),
                ),
              ),
              const SizedBox(height: 16),
              ElevatedButton.icon(
                icon: const Icon(Icons.login),
                label: const Text('JOIN ROOM'),
                style: ElevatedButton.styleFrom(
                  backgroundColor: GameColors.playerColors[2],
                  foregroundColor: Colors.white,
                  minimumSize: const Size(260, 54),
                ),
                onPressed: _joinRoom,
              ),
            ],
          ),
        ),
      ),
    );
  }

  void _joinRoom() {
    final code = _codeController.text.trim();
    if (code.isEmpty) return;
    ref.read(wsServiceProvider).send('join_room', {'room_code': code});
  }
}
