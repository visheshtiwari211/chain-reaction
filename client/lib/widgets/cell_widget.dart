import 'package:flutter/material.dart';
import '../models/cell.dart';
import '../theme/colors.dart';
import 'orb_widget.dart';

class CellWidget extends StatelessWidget {
  final Cell cell;
  final double size;
  final bool canTap;
  final VoidCallback? onTap;

  const CellWidget({
    super.key,
    required this.cell,
    required this.size,
    this.canTap = false,
    this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: canTap ? onTap : null,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        width: size,
        height: size,
        decoration: BoxDecoration(
          color: GameColors.cellTint(cell.ownerID),
          border: Border.all(
            color: GameColors.cellBorder,
            width: 0.5,
          ),
        ),
        child: cell.orbs > 0
            ? OrbWidget(
                count: cell.orbs,
                ownerID: cell.ownerID,
                cellSize: size,
              )
            : null,
      ),
    );
  }
}
