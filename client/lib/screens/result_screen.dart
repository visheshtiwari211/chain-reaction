import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../providers/game_provider.dart';
import '../providers/ws_provider.dart';
import '../providers/user_provider.dart';
import '../providers/room_provider.dart';
import '../providers/chat_provider.dart';
import '../models/game_state.dart';
import '../models/player.dart';
import '../theme/colors.dart';

class ResultScreen extends ConsumerStatefulWidget {
  const ResultScreen({super.key});

  @override
  ConsumerState<ResultScreen> createState() => _ResultScreenState();
}

class _ResultScreenState extends ConsumerState<ResultScreen>
    with SingleTickerProviderStateMixin {
  late AnimationController _controller;
  bool _listening = false;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1000),
    )..forward();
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

      if (type == 'game_started') {
        final board = BoardState.fromJson(data['board'] as Map<String, dynamic>);
        final players = (data['players'] as List)
            .map((p) => Player.fromJson(p as Map<String, dynamic>))
            .toList();
        final turn = data['turn'] as int;
        ref.read(gameProvider.notifier).setGameState(
          GameStateModel(board: board, players: players, turn: turn),
        );
        ref.read(chatProvider.notifier).clear();
        context.go('/game');
      }
    });
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final gameState = ref.watch(gameProvider);
    final playerID = ref.watch(playerIdProvider);

    final winnerID = gameState?.winnerID;
    final isWinner = winnerID == playerID;
    final winnerName = gameState?.players
        .where((p) => p.id == winnerID)
        .map((p) => p.name)
        .firstOrNull ?? 'Unknown';
    final winnerColor = winnerID != null ? GameColors.playerColor(winnerID) : Colors.white;

    return Scaffold(
      body: Center(
        child: FadeTransition(
          opacity: _controller,
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(
                isWinner ? Icons.emoji_events : Icons.sentiment_dissatisfied,
                size: 80,
                color: winnerColor,
              ),
              const SizedBox(height: 24),
              Text(
                isWinner ? 'YOU WIN!' : 'GAME OVER',
                style: TextStyle(
                  fontSize: 42,
                  fontWeight: FontWeight.w900,
                  color: winnerColor,
                  letterSpacing: 4,
                ),
              ),
              const SizedBox(height: 8),
              if (!isWinner)
                Text(
                  '$winnerName wins!',
                  style: TextStyle(
                    fontSize: 20,
                    color: winnerColor.withValues(alpha: 0.7),
                  ),
                ),
              const SizedBox(height: 48),
              ElevatedButton.icon(
                icon: const Icon(Icons.replay),
                label: const Text('REMATCH'),
                style: ElevatedButton.styleFrom(
                  backgroundColor: GameColors.playerColors[0],
                  foregroundColor: Colors.white,
                  minimumSize: const Size(200, 54),
                ),
                onPressed: () {
                  ref.read(wsServiceProvider).send('rematch');
                },
              ),
              const SizedBox(height: 16),
              TextButton(
                onPressed: () {
                  ref.read(wsServiceProvider).send('leave_room');
                  ref.read(gameProvider.notifier).reset();
                  ref.read(roomStateProvider.notifier).state = null;
                  ref.read(roomCodeProvider.notifier).state = '';
                  ref.read(chatProvider.notifier).clear();
                  context.go('/lobby');
                },
                child: const Text('LEAVE'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
