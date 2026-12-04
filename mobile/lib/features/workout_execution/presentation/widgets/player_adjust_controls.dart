import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../domain/routine_model.dart';
import 'plate_calculator_sheet.dart';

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

class _MetricBox extends StatelessWidget {
  final String title;
  final String valueText;
  final Widget? trailing;
  final String leftLabel;
  final String rightLabel;
  final VoidCallback onLeftTap;
  final VoidCallback onRightTap;

  const _MetricBox({
    required this.title,
    required this.valueText,
    this.trailing,
    required this.leftLabel,
    required this.rightLabel,
    required this.onLeftTap,
    required this.onRightTap,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 12),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: AppColors.surfaceContainerHighest),
      ),
      child: Column(
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(
                title,
                style: AppTypography.labelSmall.copyWith(
                  fontSize: 11,
                  letterSpacing: 0.7,
                  color: AppColors.outline,
                ),
              ),
              if (trailing != null) ...[
                const SizedBox(width: 6),
                trailing!,
              ],
            ],
          ),
          const SizedBox(height: 6),
          Text(
            valueText,
            style: AppTypography.displayLarge.copyWith(
              fontSize: 32,
              fontFeatures: const [FontFeature.tabularFigures()],
            ),
          ),
          const SizedBox(height: 10),
          Row(
            children: [
              Expanded(
                child: _StepperBtn(label: leftLabel, onTap: onLeftTap),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: _StepperBtn(label: rightLabel, onTap: onRightTap),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _SupersetSubRow extends StatelessWidget {
  final String letter;
  final Color accentColor;
  final String name;
  final String targetLabel;
  final double load;
  final int reps;
  final VoidCallback onPlateCalc;
  final ValueChanged<double> onLoadDelta;
  final ValueChanged<int> onRepsDelta;

  const _SupersetSubRow({
    required this.letter,
    required this.accentColor,
    required this.name,
    required this.targetLabel,
    required this.load,
    required this.reps,
    required this.onPlateCalc,
    required this.onLoadDelta,
    required this.onRepsDelta,
  });

  @override
  Widget build(BuildContext context) {
    final loadStr = load % 1 == 0 ? '${load.toInt()}.0' : load.toStringAsFixed(1);

    return Container(
      padding: const EdgeInsets.only(left: 10),
      decoration: BoxDecoration(
        border: Border(left: BorderSide(color: accentColor, width: 3)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  '$letter · $name',
                  style: TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: AppColors.onSurface,
                  ),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              InkWell(
                onTap: onPlateCalc,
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
            ],
          ),
          const SizedBox(height: 2),
          Text(
            targetLabel,
            style: const TextStyle(fontSize: 11, color: AppColors.outline),
          ),
          const SizedBox(height: 10),
          Row(
            children: [
              Expanded(
                flex: 3,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text(
                      'Load',
                      style: TextStyle(fontSize: 10, color: AppColors.outline),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      '$loadStr kg',
                      style: const TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w800,
                        color: AppColors.onSurface,
                        fontFeatures: [FontFeature.tabularFigures()],
                      ),
                    ),
                  ],
                ),
              ),
              _MiniStepButton(label: '-2.5', onTap: () => onLoadDelta(-2.5)),
              const SizedBox(width: 4),
              _MiniStepButton(label: '+2.5', onTap: () => onLoadDelta(2.5)),
              const SizedBox(width: 10),
              Expanded(
                flex: 2,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text(
                      'Reps',
                      style: TextStyle(fontSize: 10, color: AppColors.outline),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      '$reps',
                      style: const TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w800,
                        color: AppColors.onSurface,
                        fontFeatures: [FontFeature.tabularFigures()],
                      ),
                    ),
                  ],
                ),
              ),
              _MiniStepButton(label: '-1', onTap: () => onRepsDelta(-1)),
              const SizedBox(width: 4),
              _MiniStepButton(label: '+1', onTap: () => onRepsDelta(1)),
            ],
          ),
        ],
      ),
    );
  }
}

class _StepperBtn extends StatelessWidget {
  final String label;
  final VoidCallback onTap;

  const _StepperBtn({required this.label, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return Material(
      color: AppColors.surfaceContainerHigh,
      borderRadius: BorderRadius.circular(10),
      child: InkWell(
        onTap: () {
          HapticFeedback.selectionClick();
          onTap();
        },
        borderRadius: BorderRadius.circular(10),
        child: Container(
          height: 40,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: AppColors.surfaceContainerHighest),
          ),
          child: Text(
            label,
            style: const TextStyle(
              fontSize: 13,
              fontWeight: FontWeight.w700,
              color: AppColors.onSurface,
            ),
          ),
        ),
      ),
    );
  }
}

class _MiniStepButton extends StatelessWidget {
  final String label;
  final VoidCallback onTap;

  const _MiniStepButton({required this.label, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return Material(
      color: AppColors.surfaceContainerHigh,
      borderRadius: BorderRadius.circular(8),
      child: InkWell(
        onTap: () {
          HapticFeedback.selectionClick();
          onTap();
        },
        borderRadius: BorderRadius.circular(8),
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 8),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(8),
            border: Border.all(color: AppColors.surfaceContainerHighest),
          ),
          child: Text(
            label,
            style: const TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w700,
              color: AppColors.onSurface,
            ),
          ),
        ),
      ),
    );
  }
}

/// Modal queue sheet allowing quick switching, swapping, removing, or adding exercises.
class ExerciseQueueSheet extends StatelessWidget {
  final String sectionTitle;
  final List<RoutineExercise> exercises;
  final int activeIndex;
  final Map<String, int> completedCountByBlock;
  final ValueChanged<int> onSelectExercise;
  final VoidCallback onAddExercise;
  final VoidCallback onSwapCurrent;

  const ExerciseQueueSheet({
    super.key,
    required this.sectionTitle,
    required this.exercises,
    required this.activeIndex,
    required this.completedCountByBlock,
    required this.onSelectExercise,
    required this.onAddExercise,
    required this.onSwapCurrent,
  });

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 12, 20, 20),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Center(
              child: Container(
                width: 40,
                height: 4,
                decoration: BoxDecoration(
                  color: AppColors.surfaceBright,
                  borderRadius: BorderRadius.circular(2),
                ),
              ),
            ),
            const SizedBox(height: 16),
            Row(
              children: [
                Expanded(
                  child: Text(
                    sectionTitle,
                    style: AppTypography.titleLarge.copyWith(fontSize: 18),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                TextButton.icon(
                  onPressed: () {
                    Navigator.of(context).pop();
                    onSwapCurrent();
                  },
                  icon: const Icon(Icons.swap_horiz_rounded, size: 17),
                  label: const Text('Swap'),
                ),
                TextButton.icon(
                  onPressed: () {
                    Navigator.of(context).pop();
                    onAddExercise();
                  },
                  icon: const Icon(Icons.add_rounded, size: 17),
                  label: const Text('Add'),
                ),
              ],
            ),
            const SizedBox(height: 10),
            Flexible(
              child: ListView.separated(
                shrinkWrap: true,
                itemCount: exercises.length,
                separatorBuilder: (_, _) => const SizedBox(height: 8),
                itemBuilder: (_, index) {
                  final ex = exercises[index];
                  final done = completedCountByBlock[ex.blockClientId] ?? 0;
                  final total = ex.sets > 0 ? ex.sets : 3;
                  final isCurrent = index == activeIndex;
                  final isDone = done >= total;

                  return InkWell(
                    onTap: () {
                      Navigator.of(context).pop();
                      onSelectExercise(index);
                    },
                    borderRadius: BorderRadius.circular(12),
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 14,
                        vertical: 12,
                      ),
                      decoration: BoxDecoration(
                        color: isCurrent
                            ? AppColors.primary.withValues(alpha: 0.14)
                            : AppColors.surfaceContainerLow,
                        borderRadius: BorderRadius.circular(12),
                        border: Border.all(
                          color: isCurrent
                              ? AppColors.primary.withValues(alpha: 0.6)
                              : AppColors.surfaceContainerHighest,
                        ),
                      ),
                      child: Row(
                        children: [
                          Icon(
                            isDone
                                ? Icons.check_circle_rounded
                                : (isCurrent
                                    ? Icons.play_circle_fill_rounded
                                    : Icons.radio_button_unchecked_rounded),
                            size: 20,
                            color: isDone
                                ? AppColors.success
                                : (isCurrent
                                    ? AppColors.primary
                                    : AppColors.outline),
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  ex.name,
                                  style: TextStyle(
                                    fontSize: 14,
                                    fontWeight: isCurrent
                                        ? FontWeight.w700
                                        : FontWeight.w500,
                                    color: AppColors.onSurface,
                                  ),
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                ),
                                const SizedBox(height: 2),
                                Text(
                                  ex.isTimed
                                      ? '$done/$total · ${ex.formattedTargetDuration}'
                                      : '$done/$total sets · ${ex.reps} reps · ${ex.formattedTargetLoad}',
                                  style: const TextStyle(
                                    fontSize: 11,
                                    color: AppColors.outline,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                    ),
                  );
                },
              ),
            ),
          ],
        ),
      ),
    );
  }
}
