import 'package:flutter/material.dart';
import '../models/game_state.dart';
import '../theme/colors.dart';
import 'cell_widget.dart';

class BoardWidget extends StatelessWidget {
  final BoardState board;
  final int currentPlayerID;
  final bool isMyTurn;
  final void Function(int row, int col)? onCellTap;

  const BoardWidget({
    super.key,
    required this.board,
    required this.currentPlayerID,
    required this.isMyTurn,
    this.onCellTap,
  });

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final maxWidth = constraints.maxWidth;
        final maxHeight = constraints.maxHeight;

        // Calculate cell size to fit the board
        final cellW = maxWidth / board.cols;
        final cellH = maxHeight / board.rows;
        final cellSize = cellW < cellH ? cellW : cellH;

        final boardWidth = cellSize * board.cols;
        final boardHeight = cellSize * board.rows;

        return Center(
          child: Container(
            width: boardWidth,
            height: boardHeight,
            decoration: BoxDecoration(
              color: GameColors.boardBackground,
              borderRadius: BorderRadius.circular(4),
              boxShadow: [
                BoxShadow(
                  color: Colors.black.withValues(alpha: 0.5),
                  blurRadius: 20,
                  spreadRadius: 2,
                ),
              ],
            ),
            child: Column(
              children: List.generate(board.rows, (row) {
                return Row(
                  children: List.generate(board.cols, (col) {
                    final cell = board.cells[row][col];
                    final canTap = isMyTurn &&
                        (cell.ownerID == -1 || cell.ownerID == currentPlayerID);
                    return CellWidget(
                      cell: cell,
                      size: cellSize,
                      canTap: canTap,
                      onTap: () => onCellTap?.call(row, col),
                    );
                  }),
                );
              }),
            ),
          ),
        );
      },
    );
  }
}
