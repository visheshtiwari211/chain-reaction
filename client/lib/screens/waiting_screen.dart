import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../providers/ws_provider.dart';
import '../providers/room_provider.dart';
import '../providers/game_provider.dart';
import '../providers/user_provider.dart';
import '../models/room.dart';
import '../models/game_state.dart';
import '../models/player.dart';
import '../theme/colors.dart';

class WaitingScreen extends ConsumerStatefulWidget {
  const WaitingScreen({super.key});

  @override
  ConsumerState<WaitingScreen> createState() => _WaitingScreenState();
}

class _WaitingScreenState extends ConsumerState<WaitingScreen> {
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
        case 'room_state':
          if (data.containsKey('code')) {
            ref.read(roomStateProvider.notifier).state = RoomState.fromJson(data);
          }
          break;
        case 'game_started':
          final board = BoardState.fromJson(data['board'] as Map<String, dynamic>);
          final players = (data['players'] as List)
              .map((p) => Player.fromJson(p as Map<String, dynamic>))
              .toList();
          final turn = data['turn'] as int;
          ref.read(gameProvider.notifier).setGameState(
            GameStateModel(board: board, players: players, turn: turn),
          );
          context.go('/game');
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
  Widget build(BuildContext context) {
    final roomState = ref.watch(roomStateProvider);
    final roomCode = ref.watch(roomCodeProvider);
    final playerID = ref.watch(playerIdProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Game Room'),
        leading: IconButton(
          icon: const Icon(Icons.arrow_back),
          onPressed: () {
            ref.read(wsServiceProvider).send('leave_room');
            ref.read(roomStateProvider.notifier).state = null;
            ref.read(roomCodeProvider.notifier).state = '';
            context.go('/lobby');
          },
        ),
      ),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(32),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              const Text('ROOM CODE', style: TextStyle(color: Colors.grey, fontSize: 14)),
              const SizedBox(height: 8),
              GestureDetector(
                onTap: () {
                  Clipboard.setData(ClipboardData(text: roomCode));
                  ScaffoldMessenger.of(context).showSnackBar(
                    const SnackBar(content: Text('Room code copied!')),
                  );
                },
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 12),
                  decoration: BoxDecoration(
                    color: const Color(0xFF2A2A2A),
                    borderRadius: BorderRadius.circular(12),
                  ),
                  child: Text(
                    roomCode,
                    style: const TextStyle(
                      fontSize: 36,
                      fontWeight: FontWeight.bold,
                      letterSpacing: 8,
                    ),
                  ),
                ),
              ),
              const SizedBox(height: 8),
              const Text('Tap to copy', style: TextStyle(color: Colors.grey, fontSize: 12)),
              const SizedBox(height: 32),
              const Text('PLAYERS', style: TextStyle(color: Colors.grey, fontSize: 14)),
              const SizedBox(height: 12),
              ...List.generate(4, (i) {
                final hasPlayer = roomState != null && i < roomState.players.length;
                return Container(
                  width: 260,
                  margin: const EdgeInsets.symmetric(vertical: 4),
                  padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
                  decoration: BoxDecoration(
                    color: hasPlayer ? GameColors.cellTint(i) : const Color(0xFF222222),
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(
                      color: hasPlayer ? GameColors.playerColor(i).withValues(alpha: 0.5) : const Color(0xFF333333),
                    ),
                  ),
                  child: Row(
                    children: [
                      Container(
                        width: 12,
                        height: 12,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          color: hasPlayer ? GameColors.playerColor(i) : Colors.grey[800],
                        ),
                      ),
                      const SizedBox(width: 12),
                      Text(
                        hasPlayer
                            ? '${roomState.players[i].name}${roomState.players[i].isAI ? ' (AI)' : ''}'
                            : 'Waiting...',
                        style: TextStyle(
                          color: hasPlayer ? Colors.white : Colors.grey[600],
                          fontSize: 16,
                        ),
                      ),
                    ],
                  ),
                );
              }),
              const SizedBox(height: 24),
              if (playerID == 0) ...[
                Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    TextButton.icon(
                      icon: const Icon(Icons.smart_toy, size: 18),
                      label: const Text('Add Greedy AI'),
                      onPressed: () {
                        ref.read(wsServiceProvider).send('add_ai', {'ai_type': 'greedy'});
                      },
                    ),
                    const SizedBox(width: 8),
                    TextButton.icon(
                      icon: const Icon(Icons.psychology, size: 18),
                      label: const Text('Add Minimax AI'),
                      onPressed: () {
                        ref.read(wsServiceProvider).send('add_ai', {'ai_type': 'minimax'});
                      },
                    ),
                  ],
                ),
                const SizedBox(height: 16),
                ElevatedButton(
                  onPressed: (roomState?.players.length ?? 0) >= 2
                      ? () => ref.read(wsServiceProvider).send('start_game')
                      : null,
                  style: ElevatedButton.styleFrom(
                    backgroundColor: GameColors.playerColors[0],
                    foregroundColor: Colors.white,
                    minimumSize: const Size(200, 54),
                  ),
                  child: const Text('START GAME'),
                ),
              ] else
                const Text(
                  'Waiting for host to start...',
                  style: TextStyle(color: Colors.grey),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
