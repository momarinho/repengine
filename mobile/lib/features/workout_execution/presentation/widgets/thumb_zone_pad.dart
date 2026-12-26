import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:repengine_core/repengine_core.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import 'plate_calculator_sheet.dart';

part 'thumb_zone_modes.dart';
part 'thumb_zone_controls.dart';

class ThumbZonePad extends StatefulWidget {
  final double initialLoad;
  final double? initialLoadB;
  final int initialReps;
  final int? initialRepsB;
  final String exerciseName;
  final String? exerciseAName;
  final String? exerciseBName;
  final double initialRpe;
  final String? progressionNote;
  final bool showHeader;
  final bool isTimed;
  final int initialDurationSeconds;
  final bool isSuperset;
  final void Function(double load, int reps, double? rpe) onLogSet;
  final void Function(double loadA, double loadB, int repsA, int repsB, double? rpe)?
      onLogSuperset;
  final void Function(int durationSeconds)? onLogTimed;

  const ThumbZonePad({
    super.key,
    this.initialLoad = 100.0,
    this.initialLoadB,
    this.initialReps = 5,
    this.initialRepsB,
    this.exerciseName = 'Exercise',
    this.exerciseAName,
    this.exerciseBName,
    this.initialRpe = 8.0,
    this.progressionNote,
    this.showHeader = true,
    this.isTimed = false,
    this.initialDurationSeconds = 60,
    this.isSuperset = false,
    required this.onLogSet,
    this.onLogSuperset,
    this.onLogTimed,
  });

  @override
  State<ThumbZonePad> createState() => _ThumbZonePadState();
}

class _ThumbZonePadState extends State<ThumbZonePad> {
  late double _load;
  late double _loadB;
  late int _reps;
  late int _repsB;
  late double _rpe;
  late int _targetDuration;
  late int _remainingSeconds;
  Timer? _countdownTimer;
  bool _isRunning = false;

  @override
  void initState() {
    super.initState();
    _load = widget.initialLoad;
    _loadB = widget.initialLoadB ?? 0.0;
    _reps = widget.initialReps;
    _repsB = widget.initialRepsB ?? widget.initialReps;
    _rpe = widget.initialRpe;
    _targetDuration = widget.initialDurationSeconds > 0 ? widget.initialDurationSeconds : 60;
    _remainingSeconds = _targetDuration;
  }

  @override
  void didUpdateWidget(ThumbZonePad oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.initialLoad != widget.initialLoad ||
        oldWidget.initialLoadB != widget.initialLoadB ||
        oldWidget.initialReps != widget.initialReps ||
        oldWidget.initialRepsB != widget.initialRepsB ||
        oldWidget.initialDurationSeconds != widget.initialDurationSeconds ||
        oldWidget.isTimed != widget.isTimed ||
        oldWidget.isSuperset != widget.isSuperset) {
      _stopTimer();
      _load = widget.initialLoad;
      _loadB = widget.initialLoadB ?? 0.0;
      _reps = widget.initialReps;
      _repsB = widget.initialRepsB ?? widget.initialReps;
      _targetDuration =
          widget.initialDurationSeconds > 0 ? widget.initialDurationSeconds : 60;
      _remainingSeconds = _targetDuration;
    }
  }

  @override
  void dispose() {
    _countdownTimer?.cancel();
    super.dispose();
  }

  void _stopTimer() {
    _countdownTimer?.cancel();
    _countdownTimer = null;
    _isRunning = false;
  }

  void _toggleTimer() {
    if (_isRunning) {
      setState(() => _stopTimer());
      return;
    }
    if (_remainingSeconds <= 0) {
      _remainingSeconds = _targetDuration;
    }
    setState(() => _isRunning = true);
    _countdownTimer = Timer.periodic(const Duration(seconds: 1), (timer) {
      if (!mounted) {
        timer.cancel();
        return;
      }
      if (_remainingSeconds <= 1) {
        HapticFeedback.heavyImpact();
        setState(() {
          _remainingSeconds = 0;
          _stopTimer();
        });
      } else {
        setState(() => _remainingSeconds--);
      }
    });
  }

  void _adjustDuration(int delta) {
    setState(() {
      _stopTimer();
      _targetDuration = (_targetDuration + delta).clamp(10, 3600);
      _remainingSeconds = _targetDuration;
    });
    HapticFeedback.selectionClick();
  }

  void _adjustLoad(double delta, {bool isB = false}) {
    setState(() {
      if (isB) {
        _loadB = (_loadB + delta).clamp(0.0, 999.0);
      } else {
        _load = (_load + delta).clamp(0.0, 999.0);
      }
    });
    HapticFeedback.selectionClick();
  }

  void _adjustReps(int delta, {bool isB = false}) {
    setState(() {
      if (isB) {
        _repsB = (_repsB + delta).clamp(1, 100);
      } else {
        _reps = (_reps + delta).clamp(1, 100);
      }
    });
    HapticFeedback.selectionClick();
  }

  String _formatClock(int seconds) {
    final mins = (seconds ~/ 60).toString().padLeft(2, '0');
    final rem = (seconds % 60).toString().padLeft(2, '0');
    return '$mins:$rem';
  }

  String _fmtLoad(double v) => v % 1 == 0 ? v.toInt().toString() : v.toStringAsFixed(1);

  OneRepMaxResult get _oneRmResult {
    return OneRepMaxCalculator.calculate(
      exerciseName: widget.exerciseName,
      load: _load,
      reps: _reps,
      rpe: _rpe,
    );
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainerHigh,
        borderRadius: const BorderRadius.vertical(top: Radius.circular(22)),
        border: Border.all(color: AppColors.outlineVariant),
        boxShadow: const [
          BoxShadow(
            color: Colors.black54,
            blurRadius: 16,
            offset: Offset(0, -4),
          ),
        ],
      ),
      child: SafeArea(
        top: false,
        child: widget.isTimed
            ? _buildTimedPad()
            : (widget.isSuperset ? _buildSupersetPad() : _buildSinglePad()),
      ),
    );
  }

  Widget _buildRpeBar() {
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        Text(
          'RPE: ${_rpe.toStringAsFixed(1)}',
          style: AppTypography.labelSmall.copyWith(
            color: AppColors.onSurfaceVariant,
            fontWeight: FontWeight.w600,
            fontSize: 12,
          ),
        ),
        const SizedBox(width: 8),
        for (final rpeValue in [7.0, 8.0, 8.5, 9.0, 10.0])
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 2),
            child: _RpeChip(
              value: rpeValue,
              isSelected: (_rpe - rpeValue).abs() < 0.1,
              onTap: () {
                setState(() => _rpe = rpeValue);
                HapticFeedback.selectionClick();
              },
            ),
          ),
      ],
    );
  }
}
