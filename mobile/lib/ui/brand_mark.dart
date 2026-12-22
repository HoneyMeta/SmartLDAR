import 'package:flutter/material.dart';

/// The SmartLDAR mark drawn in code: a rounded hexagon cell, reticle ticks, a rising
/// vapour trace and the amber leak point. Same geometry as the web logo (64-unit grid).
class BrandMark extends StatelessWidget {
  const BrandMark({super.key, this.size = 56});

  final double size;

  @override
  Widget build(BuildContext context) {
    final dark = Theme.of(context).brightness == Brightness.dark;
    return Semantics(
      label: 'SmartLDAR',
      image: true,
      child: CustomPaint(size: Size.square(size), painter: _MarkPainter(dark: dark)),
    );
  }
}

class _MarkPainter extends CustomPainter {
  _MarkPainter({required this.dark});

  final bool dark;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.scale(size.width / 64, size.height / 64);
    final cell = dark ? const Color(0xFF3CBFC8) : const Color(0xFF006E78);
    final vapour = dark ? const Color(0xFF86DFE5) : const Color(0xFF1AA5AF);
    final leak = dark ? const Color(0xFFF5A44A) : const Color(0xFFE8912D);
    const r = Radius.circular(5.5);

    final hex = Path()
      ..moveTo(34.75, 6.09)
      ..lineTo(53.07, 16.66)
      ..arcToPoint(const Offset(55.82, 21.43), radius: r)
      ..lineTo(55.82, 42.57)
      ..arcToPoint(const Offset(53.07, 47.34), radius: r)
      ..lineTo(34.75, 57.91)
      ..arcToPoint(const Offset(29.25, 57.91), radius: r)
      ..lineTo(10.93, 47.34)
      ..arcToPoint(const Offset(8.18, 42.57), radius: r)
      ..lineTo(8.18, 21.43)
      ..arcToPoint(const Offset(10.93, 16.66), radius: r)
      ..lineTo(29.25, 6.09)
      ..arcToPoint(const Offset(34.75, 6.09), radius: r)
      ..close();
    canvas.drawPath(
      hex,
      Paint()
        ..color = cell
        ..style = PaintingStyle.stroke
        ..strokeWidth = 3.4
        ..strokeJoin = StrokeJoin.round,
    );

    final ticks = Paint()
      ..color = cell
      ..strokeWidth = 3
      ..strokeCap = StrokeCap.round;
    canvas.drawLine(const Offset(13.5, 32), const Offset(20, 32), ticks);
    canvas.drawLine(const Offset(44, 32), const Offset(50.5, 32), ticks);
    canvas.drawLine(const Offset(32, 44), const Offset(32, 50.5), ticks);

    final fade = LinearGradient(
      begin: Alignment.bottomCenter,
      end: Alignment.topCenter,
      colors: [vapour, vapour.withValues(alpha: 0)],
    ).createShader(const Rect.fromLTRB(0, 8, 64, 27));
    final wisp = Paint()
      ..shader = fade
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round;
    canvas.drawPath(
      Path()
        ..moveTo(31.2, 25.2)
        ..cubicTo(27.4, 21.6, 35.2, 18.6, 31.0, 13.0)
        ..cubicTo(29.4, 10.9, 30.6, 9.4, 31.6, 8.6),
      wisp..strokeWidth = 2.4,
    );
    canvas.saveLayer(null, Paint()..color = const Color(0xBF000000));
    canvas.drawPath(
      Path()
        ..moveTo(35.0, 26.0)
        ..cubicTo(32.6, 23.4, 38.6, 21.0, 35.8, 16.6),
      wisp..strokeWidth = 2,
    );
    canvas.restore();

    canvas.drawCircle(
      const Offset(32, 32),
      7.6,
      Paint()
        ..color = leak.withValues(alpha: 0.45)
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.6,
    );
    canvas.drawCircle(const Offset(32, 32), 4, Paint()..color = leak);
  }

  @override
  bool shouldRepaint(_MarkPainter old) => old.dark != dark;
}
