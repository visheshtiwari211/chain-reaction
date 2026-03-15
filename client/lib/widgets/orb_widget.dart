import 'package:flutter/material.dart';
import 'dart:math' as math;
import '../theme/colors.dart';

class OrbWidget extends StatefulWidget {
  final int count;
  final int ownerID;
  final double cellSize;

  const OrbWidget({
    super.key,
    required this.count,
    required this.ownerID,
    required this.cellSize,
  });

  @override
  State<OrbWidget> createState() => _OrbWidgetState();
}

class _OrbWidgetState extends State<OrbWidget> with SingleTickerProviderStateMixin {
  late AnimationController _controller;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1500),
    )..repeat();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (widget.count == 0) return const SizedBox.shrink();

    final color = GameColors.playerColor(widget.ownerID);
    final orbRadius = widget.cellSize * 0.16;

    return AnimatedBuilder(
      animation: _controller,
      builder: (context, child) {
        return CustomPaint(
          size: Size(widget.cellSize, widget.cellSize),
          painter: _OrbPainter(
            count: widget.count,
            color: color,
            orbRadius: orbRadius,
            animValue: _controller.value,
          ),
        );
      },
    );
  }
}

class _OrbPainter extends CustomPainter {
  final int count;
  final Color color;
  final double orbRadius;
  final double animValue;

  _OrbPainter({
    required this.count,
    required this.color,
    required this.orbRadius,
    required this.animValue,
  });

  @override
  void paint(Canvas canvas, Size size) {
    final center = Offset(size.width / 2, size.height / 2);
    final paint = Paint()..color = color;
    final glowPaint = Paint()
      ..color = color.withValues(alpha: 0.3)
      ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 4);

    final positions = _getOrbPositions(count, center, size.width * 0.2);

    for (final pos in positions) {
      // Bounce animation
      final bounce = math.sin(animValue * 2 * math.pi) * 2;
      final animPos = Offset(pos.dx, pos.dy + bounce);

      // Glow
      canvas.drawCircle(animPos, orbRadius + 2, glowPaint);
      // Orb
      canvas.drawCircle(animPos, orbRadius, paint);
      // Highlight
      final highlightPaint = Paint()
        ..color = Colors.white.withValues(alpha: 0.4);
      canvas.drawCircle(
        Offset(animPos.dx - orbRadius * 0.25, animPos.dy - orbRadius * 0.25),
        orbRadius * 0.35,
        highlightPaint,
      );
    }
  }

  List<Offset> _getOrbPositions(int count, Offset center, double spread) {
    if (count == 1) return [center];
    if (count == 2) {
      return [
        Offset(center.dx - spread * 0.5, center.dy),
        Offset(center.dx + spread * 0.5, center.dy),
      ];
    }
    // 3+: arrange in a circle
    final List<Offset> positions = [];
    for (int i = 0; i < count; i++) {
      final angle = (2 * math.pi * i / count) - math.pi / 2;
      positions.add(Offset(
        center.dx + spread * 0.6 * math.cos(angle),
        center.dy + spread * 0.6 * math.sin(angle),
      ));
    }
    return positions;
  }

  @override
  bool shouldRepaint(_OrbPainter old) =>
      old.count != count || old.color != color || old.animValue != animValue;
}
