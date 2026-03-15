import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../providers/game_provider.dart';
import '../providers/ws_provider.dart';
import '../providers/user_provider.dart';
import '../providers/chat_provider.dart';
import '../models/chat_message.dart';
import '../widgets/board_widget.dart';
import '../widgets/player_bar.dart';
import '../widgets/chat_panel.dart';
import '../theme/colors.dart';

class GameScreen extends ConsumerStatefulWidget {
  const GameScreen({super.key});

  @override
  ConsumerState<GameScreen> createState() => _GameScreenState();
}

class _GameScreenState extends ConsumerState<GameScreen> {
  bool _listening = false;
  bool _showChat = false;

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
        case 'move_result':
          ref.read(gameProvider.notifier).handleMoveResult(data);
          break;
        case 'game_over':
          ref.read(gameProvider.notifier).handleGameOver(data['winner_id'] as int);
          Future.delayed(const Duration(milliseconds: 500), () {
            if (mounted) context.go('/result');
          });
          break;
        case 'chat_msg':
          ref.read(chatProvider.notifier).addMessage(ChatMessage.fromJson(data));
          break;
        case 'error':
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text(data['message'] as String? ?? 'Error')),
          );
          break;
      }
    });
  }

  void _onCellTap(int row, int col) {
    final gameState = ref.read(gameProvider);
    if (gameState == null) return;

    // Prevent moves while animating
    final notifier = ref.read(gameProvider.notifier);
    if (notifier.isAnimating) return;

    ref.read(wsServiceProvider).send('place_orb', {'row': row, 'col': col});
  }

  @override
  Widget build(BuildContext context) {
    final gameState = ref.watch(gameProvider);
    final playerID = ref.watch(playerIdProvider);
    final isWide = MediaQuery.of(context).size.width > 700;

    if (gameState == null) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }

    final isMyTurn = gameState.players[gameState.turn].id == playerID;

    final boardSection = Column(
      children: [
        PlayerBar(players: gameState.players, currentTurn: gameState.turn),
        if (isMyTurn)
          Container(
            padding: const EdgeInsets.symmetric(vertical: 4),
            child: Text(
              'YOUR TURN',
              style: TextStyle(
                color: GameColors.playerColor(playerID),
                fontWeight: FontWeight.bold,
                fontSize: 14,
                letterSpacing: 2,
              ),
            ),
          ),
        Expanded(
          child: Padding(
            padding: const EdgeInsets.all(8),
            child: BoardWidget(
              board: gameState.board,
              currentPlayerID: playerID,
              isMyTurn: isMyTurn,
              onCellTap: _onCellTap,
            ),
          ),
        ),
      ],
    );

    return Scaffold(
      appBar: AppBar(
        title: const Text('Chain Reaction'),
        automaticallyImplyLeading: false,
        actions: [
          if (!isWide)
            IconButton(
              icon: Icon(_showChat ? Icons.close : Icons.chat),
              onPressed: () => setState(() => _showChat = !_showChat),
            ),
        ],
      ),
      body: isWide
          ? Row(
              children: [
                Expanded(child: boardSection),
                const ChatPanel(),
              ],
            )
          : Stack(
              children: [
                boardSection,
                if (_showChat)
                  Positioned(
                    right: 0,
                    top: 0,
                    bottom: 0,
                    child: const ChatPanel(),
                  ),
              ],
            ),
    );
  }
}
