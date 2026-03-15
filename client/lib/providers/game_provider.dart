import 'dart:async';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../models/game_state.dart';
import '../models/player.dart';

class GameNotifier extends StateNotifier<GameStateModel?> {
  final List<Snapshot> _snapshotQueue = [];
  Timer? _animationTimer;
  bool _animating = false;

  GameNotifier() : super(null);

  bool get isAnimating => _animating;

  void setGameState(GameStateModel gs) {
    state = gs;
  }

  void handleMoveResult(Map<String, dynamic> data) {
    final board = BoardState.fromJson(data['board'] as Map<String, dynamic>);
    final players = (data['players'] as List)
        .map((p) => Player.fromJson(p as Map<String, dynamic>))
        .toList();
    final turn = data['turn'] as int;

    final snapshots = (data['snapshots'] as List?)
        ?.map((s) => Snapshot.fromJson(s as Map<String, dynamic>))
        .toList() ?? [];

    if (snapshots.isEmpty) {
      state = state?.copyWith(board: board, players: players, turn: turn) ??
          GameStateModel(board: board, players: players, turn: turn);
      return;
    }

    // Queue snapshots for animation
    _snapshotQueue.addAll(snapshots);
    _playSnapshots(players, turn, board);
  }

  void _playSnapshots(List<Player> players, int finalTurn, BoardState finalBoard) {
    if (_animating) return;
    _animating = true;

    _animationTimer = Timer.periodic(const Duration(milliseconds: 300), (timer) {
      if (_snapshotQueue.isEmpty) {
        timer.cancel();
        _animating = false;
        // Set final state
        state = state?.copyWith(board: finalBoard, players: players, turn: finalTurn) ??
            GameStateModel(board: finalBoard, players: players, turn: finalTurn);
        return;
      }

      final snapshot = _snapshotQueue.removeAt(0);
      state = state?.copyWith(board: snapshot.board, players: players) ??
          GameStateModel(board: snapshot.board, players: players, turn: finalTurn);
    });
  }

  void handleGameOver(int winnerID) {
    if (state != null) {
      state = state!.copyWith(isFinished: true, winnerID: winnerID);
    }
  }

  void reset() {
    _animationTimer?.cancel();
    _snapshotQueue.clear();
    _animating = false;
    state = null;
  }

  @override
  void dispose() {
    _animationTimer?.cancel();
    super.dispose();
  }
}

final gameProvider = StateNotifierProvider<GameNotifier, GameStateModel?>((ref) {
  return GameNotifier();
});
