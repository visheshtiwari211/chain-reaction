import 'package:flutter/material.dart';

class GameColors {
  static const Color boardBackground = Color(0xFF1E1E1E);
  static const Color cellBorder = Color(0xFF333333);
  static const Color cellEmpty = Color(0xFF2A2A2A);

  static const List<Color> playerColors = [
    Color(0xFFE53935), // Red
    Color(0xFF1E88E5), // Blue
    Color(0xFF43A047), // Green
    Color(0xFFFDD835), // Yellow
  ];

  static Color playerColor(int playerID) {
    if (playerID >= 0 && playerID < playerColors.length) {
      return playerColors[playerID];
    }
    return Colors.grey;
  }

  static Color cellTint(int ownerID) {
    if (ownerID < 0) return cellEmpty;
    return playerColor(ownerID).withValues(alpha: 0.15);
  }
}
