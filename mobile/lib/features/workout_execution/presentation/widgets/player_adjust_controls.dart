import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../domain/routine_model.dart';
import 'plate_calculator_sheet.dart';

part 'player_adjust_widgets.dart';

/// Clean, low-clutter adjustment controls rendered inline in the workout player
/// for Single Exercise, Superset (A+B), or Timed Effort modes.
class PlayerAdjustControls extends StatefulWidget {
  final bool isTimed;
  final bool isSuperset;
  final String exerciseAName;
  final String exerciseBName;
  final String targetRepsA;
  final String targetRepsB;
  final double targetLoadA;
  final double targetLoadB;
  final double load;
  final double loadB;
  final int reps;
  final int repsB;
  final double rpe;
  final int timedSeconds;
  final ValueChanged<double> onLoadChanged;
  final ValueChanged<double> onLoadBChanged;
  final ValueChanged<int> onRepsChanged;
  final ValueChanged<int> onRepsBChanged;
  final ValueChanged<double> onRpeChanged;
  final ValueChanged<int> onTimedSecondsChanged;

  const PlayerAdjustControls({
    super.key,
    required this.isTimed,
    required this.isSuperset,
    required this.exerciseAName,
    required this.exerciseBName,
    required this.targetRepsA,
    required this.targetRepsB,
    required this.targetLoadA,
    required this.targetLoadB,
    required this.load,
    required this.loadB,
    required this.reps,
    required this.repsB,
    required this.rpe,
    required this.timedSeconds,
    required this.onLoadChanged,
    required this.onLoadBChanged,
    required this.onRepsChanged,
    required this.onRepsBChanged,
    required this.onRpeChanged,
    required this.onTimedSecondsChanged,
  });

  @override
  State<PlayerAdjustControls> createState() => _PlayerAdjustControlsState();
}

class _PlayerAdjustControlsState extends State<PlayerAdjustControls> {
  bool _rpeExpanded = false;
  bool _timerRunning = false;
  Timer? _countdown;

  @override
  void dispose() {
    _countdown?.cancel();
    super.dispose();
  }

  void _toggleTimedClock() {
    HapticFeedback.lightImpact();
    if (_timerRunning) {
      _countdown?.cancel();
      setState(() => _timerRunning = false);
      return;
    }
    setState(() => _timerRunning = true);
    _countdown = Timer.periodic(const Duration(seconds: 1), (timer) {
      if (!mounted) {
        timer.cancel();
        return;
      }
      if (widget.timedSeconds <= 1) {
        timer.cancel();
        setState(() => _timerRunning = false);
        widget.onTimedSecondsChanged(0);
        HapticFeedback.heavyImpact();
      } else {
        widget.onTimedSecondsChanged(widget.timedSeconds - 1);
      }
    });
  }

  String _formatLoad(double v) =>
      v % 1 == 0 ? '${v.toInt()}.0' : v.toStringAsFixed(1);

  String _formatClock(int totalSec) {
    final s = totalSec < 0 ? 0 : totalSec;
    return '${(s ~/ 60).toString().padLeft(2, '0')}:${(s % 60).toString().padLeft(2, '0')}';
  }

  @override
  Widget build(BuildContext context) {
    if (widget.isTimed) {
      return _buildTimedControls();
    }
    if (widget.isSuperset) {
      return Column(
        children: [
          _buildSupersetCard(context),
          const SizedBox(height: 12),
          _buildRpeChip(),
        ],
      );
    }
    return Column(
      children: [
        _buildSingleControls(context),
        const SizedBox(height: 12),
        _buildRpeChip(),
      ],
    );
  }

  Widget _buildTimedControls() {
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: AppColors.surfaceContainerHighest),
      ),
      child: Column(
        children: [
          Text(
            'TIMED EFFORT',
            style: AppTypography.labelSmall.copyWith(
              color: AppColors.tertiary,
              letterSpacing: 1.2,
              fontWeight: FontWeight.w800,
            ),
          ),
          const SizedBox(height: 10),
          Text(
            _formatClock(widget.timedSeconds),
            style: AppTypography.displayLarge.copyWith(
              fontSize: 44,
              fontFeatures: const [FontFeature.tabularFigures()],
            ),
          ),
          const SizedBox(height: 14),
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              _StepperBtn(
                label: '-30s',
                onTap: () => widget.onTimedSecondsChanged(
                  (widget.timedSeconds - 30).clamp(10, 3600),
                ),
              ),
              const SizedBox(width: 8),
              _StepperBtn(
                label: '-15s',
                onTap: () => widget.onTimedSecondsChanged(
                  (widget.timedSeconds - 15).clamp(10, 3600),
                ),
              ),
              const SizedBox(width: 10),
              FilledButton.icon(
                onPressed: _toggleTimedClock,
                icon: Icon(
                  _timerRunning ? Icons.pause_rounded : Icons.play_arrow_rounded,
                  size: 20,
                ),
                label: Text(_timerRunning ? 'Pause' : 'Start'),
                style: FilledButton.styleFrom(
                  backgroundColor: AppColors.tertiary,
                  foregroundColor: AppColors.onTertiary,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 16,
                    vertical: 10,
                  ),
                ),
              ),
              const SizedBox(width: 10),
              _StepperBtn(
                label: '+15s',
                onTap: () => widget.onTimedSecondsChanged(
                  (widget.timedSeconds + 15).clamp(10, 3600),
                ),
              ),
              const SizedBox(width: 8),
              _StepperBtn(
                label: '+30s',
                onTap: () => widget.onTimedSecondsChanged(
                  (widget.timedSeconds + 30).clamp(10, 3600),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _buildSingleControls(BuildContext context) {
    return Row(
      children: [
        Expanded(
          child: _MetricBox(
            title: 'LOAD (KG)',
            valueText: _formatLoad(widget.load),
            trailing: InkWell(
              onTap: () => PlateCalculatorSheet.show(
                context,
                widget.load > 0 ? widget.load : 20.0,
              ),
              borderRadius: BorderRadius.circular(6),
              child: const Padding(
                padding: EdgeInsets.all(2),
                child: Icon(
                  Icons.calculate_outlined,
                  size: 16,
                  color: AppColors.outline,
                ),
              ),
            ),
            leftLabel: '-2.5',
            rightLabel: '+2.5',
            onLeftTap: () => widget.onLoadChanged(
              (widget.load - 2.5).clamp(0.0, 1000.0),
            ),
            onRightTap: () => widget.onLoadChanged(
              (widget.load + 2.5).clamp(0.0, 1000.0),
            ),
          ),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: _MetricBox(
            title: 'REPS',
            valueText: '${widget.reps}',
            leftLabel: '-1',
            rightLabel: '+1',
            onLeftTap: () =>
                widget.onRepsChanged((widget.reps - 1).clamp(1, 500)),
            onRightTap: () =>
                widget.onRepsChanged((widget.reps + 1).clamp(1, 500)),
          ),
        ),
      ],
    );
  }

  Widget _buildSupersetCard(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: AppColors.surfaceContainerHighest),
      ),
      child: Column(
        children: [
          _SupersetSubRow(
            letter: 'A',
            accentColor: AppColors.tertiary,
            name: widget.exerciseAName,
            targetLabel:
                'Target: ${widget.targetRepsA} reps${widget.targetLoadA > 0 ? ' · ${widget.targetLoadA.toStringAsFixed(widget.targetLoadA % 1 == 0 ? 0 : 1)} kg' : ''}',
            load: widget.load,
            reps: widget.reps,
            onPlateCalc: () => PlateCalculatorSheet.show(
              context,
              widget.load > 0 ? widget.load : 20.0,
            ),
            onLoadDelta: (d) =>
                widget.onLoadChanged((widget.load + d).clamp(0.0, 1000.0)),
            onRepsDelta: (d) =>
                widget.onRepsChanged((widget.reps + d).clamp(1, 500)),
          ),
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 12),
            child: Divider(height: 1, color: AppColors.surfaceContainerHighest),
          ),
          _SupersetSubRow(
            letter: 'B',
            accentColor: AppColors.secondary,
            name: widget.exerciseBName,
            targetLabel:
                'Target: ${widget.targetRepsB} reps${widget.targetLoadB > 0 ? ' · ${widget.targetLoadB.toStringAsFixed(widget.targetLoadB % 1 == 0 ? 0 : 1)} kg' : ''}',
            load: widget.loadB,
            reps: widget.repsB,
            onPlateCalc: () => PlateCalculatorSheet.show(
              context,
              widget.loadB > 0 ? widget.loadB : 20.0,
            ),
            onLoadDelta: (d) =>
                widget.onLoadBChanged((widget.loadB + d).clamp(0.0, 1000.0)),
            onRepsDelta: (d) =>
                widget.onRepsBChanged((widget.repsB + d).clamp(1, 500)),
          ),
        ],
      ),
    );
  }

  Widget _buildRpeChip() {
    const rpeOptions = [7.0, 8.0, 8.5, 9.0, 10.0];
    final formattedRpe =
        widget.rpe % 1 == 0 ? '${widget.rpe.toInt()}' : '${widget.rpe}';

    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        InkWell(
          key: const Key('rpe_toggle_chip'),
          onTap: () {
            HapticFeedback.selectionClick();
            setState(() => _rpeExpanded = !_rpeExpanded);
          },
          borderRadius: BorderRadius.circular(999),
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
            decoration: BoxDecoration(
              color: AppColors.surfaceContainer,
              borderRadius: BorderRadius.circular(999),
              border: Border.all(color: AppColors.surfaceContainerHighest),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  'RPE $formattedRpe',
                  style: const TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w700,
                    color: AppColors.onSurfaceVariant,
                  ),
                ),
                const SizedBox(width: 4),
                Icon(
                  _rpeExpanded
                      ? Icons.keyboard_arrow_up_rounded
                      : Icons.keyboard_arrow_down_rounded,
                  size: 16,
                  color: AppColors.outline,
                ),
              ],
            ),
          ),
        ),
        if (_rpeExpanded) ...[
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            children: rpeOptions.map((val) {
              final selected = (widget.rpe - val).abs() < 0.05;
              final txt = val % 1 == 0 ? '${val.toInt()}' : '$val';
              return InkWell(
                onTap: () {
                  HapticFeedback.selectionClick();
                  widget.onRpeChanged(val);
                  setState(() => _rpeExpanded = false);
                },
                borderRadius: BorderRadius.circular(10),
                child: Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 6,
                  ),
                  decoration: BoxDecoration(
                    color: selected
                        ? AppColors.primary
                        : AppColors.surfaceContainer,
                    borderRadius: BorderRadius.circular(10),
                    border: Border.all(
                      color: selected
                          ? AppColors.primary
                          : AppColors.surfaceContainerHighest,
                    ),
                  ),
                  child: Text(
                    txt,
                    style: TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w700,
                      color: selected
                          ? AppColors.onPrimary
                          : AppColors.onSurface,
                    ),
                  ),
                ),
              );
            }).toList(),
          ),
        ],
      ],
    );
  }
}
