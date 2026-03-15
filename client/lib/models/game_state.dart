import 'cell.dart';
import 'player.dart';

class BoardState {
  final int rows;
  final int cols;
  final List<List<Cell>> cells;

  const BoardState({required this.rows, required this.cols, required this.cells});

  factory BoardState.fromJson(Map<String, dynamic> json) {
    final rows = json['rows'] as int;
    final cols = json['cols'] as int;
    final rawCells = json['cells'] as List;
    final cells = rawCells.map((row) {
      return (row as List).map((cell) => Cell.fromJson(cell as Map<String, dynamic>)).toList();
    }).toList();
    return BoardState(rows: rows, cols: cols, cells: cells);
  }
}

class ExplodedCell {
  final int row;
  final int col;

  const ExplodedCell({required this.row, required this.col});

  factory ExplodedCell.fromJson(Map<String, dynamic> json) {
    return ExplodedCell(row: json['row'] as int, col: json['col'] as int);
  }
}

class Snapshot {
  final BoardState board;
  final List<ExplodedCell> exploded;

  const Snapshot({required this.board, required this.exploded});

  factory Snapshot.fromJson(Map<String, dynamic> json) {
    return Snapshot(
      board: BoardState.fromJson(json['board'] as Map<String, dynamic>),
      exploded: (json['exploded'] as List)
          .map((e) => ExplodedCell.fromJson(e as Map<String, dynamic>))
          .toList(),
    );
  }
}

class GameStateModel {
  final BoardState board;
  final List<Player> players;
  final int turn;
  final bool isFinished;
  final int? winnerID;

  const GameStateModel({
    required this.board,
    required this.players,
    required this.turn,
    this.isFinished = false,
    this.winnerID,
  });

  GameStateModel copyWith({
    BoardState? board,
    List<Player>? players,
    int? turn,
    bool? isFinished,
    int? winnerID,
  }) {
    return GameStateModel(
      board: board ?? this.board,
      players: players ?? this.players,
      turn: turn ?? this.turn,
      isFinished: isFinished ?? this.isFinished,
      winnerID: winnerID ?? this.winnerID,
    );
  }
}
