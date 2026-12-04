import 'dart:async';
import 'dart:math' as math;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../core/theme/app_colors.dart';

/// Compact floating rest timer pill docked smoothly above the bottom player bar
/// without blocking the set matrix above.
class CompactRestTimerBar extends StatefulWidget {
  final int totalSeconds;
  final String subtitle;
  final VoidCallback onFinished;
  final VoidCallback onDismissed;

  const CompactRestTimerBar({
    super.key,
    required this.totalSeconds,
    required this.subtitle,
    required this.onFinished,
    required this.onDismissed,
  });

  @override
  State<CompactRestTimerBar> createState() => _CompactRestTimerBarState();
}

class _CompactRestTimerBarState extends State<CompactRestTimerBar> {
  late int _remainingSeconds;
  late int _initialSeconds;
  Timer? _ticker;

  @override
  void initState() {
    super.initState();
    _initialSeconds = widget.totalSeconds > 0 ? widget.totalSeconds : 60;
    _remainingSeconds = _initialSeconds;
    _startTimer();
  }

  void _startTimer() {
    _ticker?.cancel();
    _ticker = Timer.periodic(const Duration(seconds: 1), (timer) {
      if (_remainingSeconds <= 1) {
        timer.cancel();
        HapticFeedback.heavyImpact();
        widget.onFinished();
      } else {
        setState(() => _remainingSeconds--);
        if (_remainingSeconds <= 3) {
          HapticFeedback.lightImpact();
        }
      }
    });
  }

  void _adjustSeconds(int delta) {
    HapticFeedback.selectionClick();
    final updated = _remainingSeconds + delta;
    if (updated <= 0) {
      _ticker?.cancel();
      widget.onDismissed();
      return;
    }
    setState(() {
      _remainingSeconds = updated;
      if (_remainingSeconds > _initialSeconds) {
        _initialSeconds = _remainingSeconds;
      }
    });
  }

  @override
  void dispose() {
    _ticker?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final progress =
        _initialSeconds > 0 ? (_remainingSeconds / _initialSeconds).clamp(0.0, 1.0) : 0.0;
    final mins = (_remainingSeconds ~/ 60).toString().padLeft(2, '0');
    final secs = (_remainingSeconds % 60).toString().padLeft(2, '0');

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: AppColors.surfaceContainerHighest),
        boxShadow: const [
          BoxShadow(
            color: Colors.black54,
            blurRadius: 16,
            offset: Offset(0, 6),
          ),
        ],
      ),
      child: Row(
        children: [
          SizedBox(
            width: 44,
            height: 44,
            child: CustomPaint(
              painter: _MiniRingPainter(progress: progress),
              child: Center(
                child: Text(
                  '$mins:$secs',
                  style: const TextStyle(
                    fontSize: 11,
                    fontWeight: FontWeight.w800,
                    color: AppColors.onSurface,
                    fontFeatures: [FontFeature.tabularFigures()],
                  ),
                ),
              ),
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                const Text(
                  'Rest Timer',
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w700,
                    color: AppColors.onSurface,
                  ),
                ),
                Text(
                  widget.subtitle,
                  style: const TextStyle(
                    fontSize: 11,
                    color: AppColors.outline,
                  ),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ],
            ),
          ),
          _QuickSecChip(label: '-15s', onTap: () => _adjustSeconds(-15)),
          const SizedBox(width: 6),
          _QuickSecChip(label: '+15s', onTap: () => _adjustSeconds(15)),
          const SizedBox(width: 6),
          Tooltip(
            message: 'Skip Rest',
            child: InkWell(
              onTap: widget.onDismissed,
              borderRadius: BorderRadius.circular(8),
              child: const Padding(
                padding: EdgeInsets.symmetric(horizontal: 8, vertical: 8),
                child: Text(
                  'Skip',
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w800,
                    color: AppColors.primary,
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _QuickSecChip extends StatelessWidget {
  final String label;
  final VoidCallback onTap;

  const _QuickSecChip({required this.label, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(8),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 6),
        decoration: BoxDecoration(
          color: AppColors.surfaceContainerLow,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: AppColors.surfaceContainerHighest),
        ),
        child: Text(
          label,
          style: const TextStyle(
            fontSize: 11,
            fontWeight: FontWeight.w700,
            color: AppColors.onSurface,
          ),
        ),
      ),
    );
  }
}

class _MiniRingPainter extends CustomPainter {
  final double progress;

  _MiniRingPainter({required this.progress});

  @override
  void paint(Canvas canvas, Size size) {
    final center = Offset(size.width / 2, size.height / 2);
    final radius = size.width / 2 - 3;

    final trackPaint = Paint()
      ..color = AppColors.surfaceContainerLowest
      ..style = PaintingStyle.stroke
      ..strokeWidth = 3.5;
    canvas.drawCircle(center, radius, trackPaint);

    final arcPaint = Paint()
      ..color = progress > 0.25 ? AppColors.tertiary : AppColors.error
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..strokeWidth = 3.5;

    canvas.drawArc(
      Rect.fromCircle(center: center, radius: radius),
      -math.pi / 2,
      2 * math.pi * progress,
      false,
      arcPaint,
    );
  }

  @override
  bool shouldRepaint(covariant _MiniRingPainter oldDelegate) =>
      oldDelegate.progress != progress;
}
