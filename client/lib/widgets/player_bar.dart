import 'package:flutter/material.dart';
import '../models/player.dart';
import '../theme/colors.dart';

class PlayerBar extends StatelessWidget {
  final List<Player> players;
  final int currentTurn;

  const PlayerBar({
    super.key,
    required this.players,
    required this.currentTurn,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: players.map((player) {
          final isActive = player.id == currentTurn && player.alive;
          final color = GameColors.playerColor(player.id);

          return AnimatedContainer(
            duration: const Duration(milliseconds: 300),
            margin: const EdgeInsets.symmetric(horizontal: 4),
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            decoration: BoxDecoration(
              color: isActive ? color.withValues(alpha: 0.2) : Colors.transparent,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(
                color: isActive ? color : color.withValues(alpha: 0.3),
                width: isActive ? 2 : 1,
              ),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Container(
                  width: 10,
                  height: 10,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: player.alive ? color : Colors.grey[700],
                  ),
                ),
                const SizedBox(width: 6),
                Text(
                  player.name,
                  style: TextStyle(
                    color: player.alive ? Colors.white : Colors.grey[600],
                    fontWeight: isActive ? FontWeight.bold : FontWeight.normal,
                    fontSize: 13,
                    decoration: player.alive ? null : TextDecoration.lineThrough,
                  ),
                ),
                if (isActive) ...[
                  const SizedBox(width: 4),
                  Icon(Icons.arrow_left, color: color, size: 16),
                ],
              ],
            ),
          );
        }).toList(),
      ),
    );
  }
}
