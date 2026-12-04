import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:repengine_core/repengine_core.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import 'plate_calculator_sheet.dart';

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

  Widget _buildTimedPad() {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (widget.showHeader) ...[
          Text(
            widget.exerciseName.toUpperCase(),
            style: AppTypography.labelSmall.copyWith(
              color: AppColors.onSurfaceVariant,
              letterSpacing: 1.1,
              fontWeight: FontWeight.bold,
              fontSize: 12,
            ),
            overflow: TextOverflow.ellipsis,
          ),
          const SizedBox(height: 6),
        ],
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
          decoration: BoxDecoration(
            color: AppColors.surfaceContainer,
            borderRadius: BorderRadius.circular(14),
          ),
          child: Column(
            children: [
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  const Text('TIMED EFFORT', style: AppTypography.labelSmall),
                  Text(
                    'Target: ${_formatClock(_targetDuration)} (${_targetDuration}s)',
                    style: AppTypography.labelSmall.copyWith(color: AppColors.onSurfaceVariant),
                  ),
                ],
              ),
              const SizedBox(height: 6),
              Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Text(
                    _formatClock(_remainingSeconds),
                    style: AppTypography.displayLarge.copyWith(
                      fontSize: 38,
                      color: _isRunning ? AppColors.primary : AppColors.onBackground,
                    ),
                  ),
                  const SizedBox(width: 14),
                  FilledButton.tonalIcon(
                    onPressed: _toggleTimer,
                    icon: Icon(_isRunning ? Icons.pause_rounded : Icons.play_arrow_rounded),
                    label: Text(_isRunning ? 'Pause' : 'Start'),
                  ),
                ],
              ),
              const SizedBox(height: 8),
              Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  _QuickButton(label: '-30s', onTap: () => _adjustDuration(-30)),
                  const SizedBox(width: 6),
                  _QuickButton(label: '-15s', onTap: () => _adjustDuration(-15)),
                  const SizedBox(width: 6),
                  _QuickButton(label: '+15s', onTap: () => _adjustDuration(15)),
                  const SizedBox(width: 6),
                  _QuickButton(label: '+30s', onTap: () => _adjustDuration(30)),
                ],
              ),
            ],
          ),
        ),
        const SizedBox(height: 10),
        ElevatedButton(
          onPressed: () {
            _stopTimer();
            HapticFeedback.mediumImpact();
            if (widget.onLogTimed != null) {
              widget.onLogTimed!(_targetDuration);
            } else {
              widget.onLogSet(0.0, _targetDuration, null);
            }
          },
          style: ElevatedButton.styleFrom(
            backgroundColor: AppColors.primaryContainer,
            foregroundColor: AppColors.onBackground,
            minimumSize: const Size.fromHeight(52),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(14),
            ),
          ),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              const Icon(Icons.check_circle_outline, size: 22),
              const SizedBox(width: 8),
              Text(
                'LOG TIMED SET (${_formatClock(_targetDuration)})',
                style: AppTypography.labelLarge.copyWith(
                  color: AppColors.onBackground,
                  fontSize: 16,
                  fontWeight: FontWeight.bold,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildSupersetPad() {
    final nameA = widget.exerciseAName ?? 'Exercise A';
    final nameB = widget.exerciseBName ?? 'Exercise B';

    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (widget.showHeader) ...[
          Text(
            widget.exerciseName.toUpperCase(),
            style: AppTypography.labelSmall.copyWith(
              color: AppColors.onSurfaceVariant,
              letterSpacing: 1.1,
              fontWeight: FontWeight.bold,
              fontSize: 12,
            ),
            overflow: TextOverflow.ellipsis,
          ),
          const SizedBox(height: 6),
        ],
        _SupersetRowControl(
          badge: 'A',
          name: nameA,
          load: _load,
          reps: _reps,
          onAdjustLoad: (d) => _adjustLoad(d, isB: false),
          onAdjustReps: (d) => _adjustReps(d, isB: false),
          onOpenPlateCalc: () => PlateCalculatorSheet.show(context, _load),
        ),
        const SizedBox(height: 6),
        _SupersetRowControl(
          badge: 'B',
          name: nameB,
          load: _loadB,
          reps: _repsB,
          onAdjustLoad: (d) => _adjustLoad(d, isB: true),
          onAdjustReps: (d) => _adjustReps(d, isB: true),
          onOpenPlateCalc: () => PlateCalculatorSheet.show(context, _loadB),
        ),
        const SizedBox(height: 8),
        _buildRpeBar(),
        const SizedBox(height: 8),
        ElevatedButton(
          onPressed: () {
            HapticFeedback.mediumImpact();
            if (widget.onLogSuperset != null) {
              widget.onLogSuperset!(_load, _loadB, _reps, _repsB, _rpe);
            } else {
              widget.onLogSet(_load, _reps, _rpe);
            }
          },
          style: ElevatedButton.styleFrom(
            backgroundColor: AppColors.primaryContainer,
            foregroundColor: AppColors.onBackground,
            minimumSize: const Size.fromHeight(50),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(14),
            ),
          ),
          child: FittedBox(
            fit: BoxFit.scaleDown,
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                const Icon(Icons.check_circle_outline, size: 22),
                const SizedBox(width: 8),
                Text(
                  'LOG SET (${_fmtLoad(_load)}/${_fmtLoad(_loadB)} kg × $_reps/$_repsB)',
                  style: AppTypography.labelLarge.copyWith(
                    color: AppColors.onBackground,
                    fontSize: 16,
                    fontWeight: FontWeight.bold,
                  ),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildSinglePad() {
    final result = _oneRmResult;

    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (widget.showHeader) ...[
          Text(
            widget.exerciseName.toUpperCase(),
            style: AppTypography.labelSmall.copyWith(
              color: AppColors.onSurfaceVariant,
              letterSpacing: 1.2,
              fontWeight: FontWeight.bold,
              fontSize: 13,
            ),
            overflow: TextOverflow.ellipsis,
          ),
          const SizedBox(height: 4),
        ],
        if (widget.progressionNote != null && widget.progressionNote!.isNotEmpty) ...[
          Container(
            margin: const EdgeInsets.only(bottom: 6),
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
            decoration: BoxDecoration(
              color: AppColors.primaryContainer.withValues(alpha: 0.15),
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: AppColors.primary.withValues(alpha: 0.3)),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                const Icon(Icons.trending_up, size: 15, color: AppColors.primary),
                const SizedBox(width: 6),
                Flexible(
                  child: Text(
                    widget.progressionNote!,
                    style: AppTypography.labelSmall.copyWith(
                      color: AppColors.primary,
                      fontWeight: FontWeight.w600,
                      fontSize: 12,
                    ),
                    textAlign: TextAlign.center,
                  ),
                ),
              ],
            ),
          ),
        ],

        if (_load > 0) ...[
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
            decoration: BoxDecoration(
              color: AppColors.surfaceContainerLowest,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(color: AppColors.primary.withValues(alpha: 0.3)),
            ),
            child: FittedBox(
              fit: BoxFit.scaleDown,
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const Icon(Icons.bolt, size: 15, color: AppColors.primary),
                  const SizedBox(width: 4),
                  Text(
                    'Consensus 1RM: ${result.consensus1RM.toStringAsFixed(1)} kg',
                    style: AppTypography.labelSmall.copyWith(
                      color: AppColors.primary,
                      fontWeight: FontWeight.w700,
                      fontSize: 12,
                    ),
                  ),
                  const SizedBox(width: 6),
                  Text(
                    '(±${result.stdDev.toStringAsFixed(1)} kg)',
                    style: AppTypography.labelSmall.copyWith(
                      color: AppColors.onSurfaceVariant,
                      fontSize: 11,
                    ),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 6),
        ],

        _buildRpeBar(),
        const SizedBox(height: 6),

        Row(
          children: [
            Expanded(
              child: Container(
                padding: const EdgeInsets.all(8),
                decoration: BoxDecoration(
                  color: AppColors.surfaceContainer,
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Column(
                  children: [
                    FittedBox(
                      fit: BoxFit.scaleDown,
                      child: Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          const Text('LOAD (KG)', style: AppTypography.labelSmall),
                          const SizedBox(width: 4),
                          Tooltip(
                            message: 'Plate Calculator',
                            child: InkWell(
                              key: const Key('plate_calculator_btn'),
                              onTap: () => PlateCalculatorSheet.show(context, _load),
                              borderRadius: BorderRadius.circular(8),
                              child: const Padding(
                                padding: EdgeInsets.symmetric(horizontal: 4, vertical: 2),
                                child: Icon(
                                  Icons.calculate_rounded,
                                  size: 15,
                                  color: AppColors.primary,
                                ),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(height: 4),
                    GestureDetector(
                      onTap: () => PlateCalculatorSheet.show(context, _load),
                      child: Text(
                        _load.toStringAsFixed(1),
                        style: AppTypography.displayLarge.copyWith(fontSize: 32),
                      ),
                    ),
                    const SizedBox(height: 6),
                    FittedBox(
                      fit: BoxFit.scaleDown,
                      child: Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          _QuickButton(label: '-5', onTap: () => _adjustLoad(-5.0)),
                          const SizedBox(width: 4),
                          _QuickButton(label: '-2.5', onTap: () => _adjustLoad(-2.5)),
                          const SizedBox(width: 4),
                          _QuickButton(label: '+2.5', onTap: () => _adjustLoad(2.5)),
                          const SizedBox(width: 4),
                          _QuickButton(label: '+5', onTap: () => _adjustLoad(5.0)),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Container(
                padding: const EdgeInsets.all(8),
                decoration: BoxDecoration(
                  color: AppColors.surfaceContainer,
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Column(
                  children: [
                    const Text('REPS', style: AppTypography.labelSmall),
                    const SizedBox(height: 4),
                    Text(
                      '$_reps',
                      style: AppTypography.displayLarge.copyWith(fontSize: 32),
                    ),
                    const SizedBox(height: 6),
                    Row(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        _QuickButton(
                          label: '-1',
                          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 7),
                          onTap: () => _adjustReps(-1),
                        ),
                        const SizedBox(width: 8),
                        _QuickButton(
                          label: '+1',
                          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 7),
                          onTap: () => _adjustReps(1),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: 8),
        ElevatedButton(
          onPressed: () {
            HapticFeedback.mediumImpact();
            widget.onLogSet(_load, _reps, _rpe);
          },
          style: ElevatedButton.styleFrom(
            backgroundColor: AppColors.primaryContainer,
            foregroundColor: AppColors.onBackground,
            minimumSize: const Size.fromHeight(52),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(14),
            ),
          ),
          child: FittedBox(
            fit: BoxFit.scaleDown,
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                const Icon(Icons.check_circle_outline, size: 22),
                const SizedBox(width: 8),
                Text(
                  'LOG SET ($_load kg × $_reps)',
                  style: AppTypography.labelLarge.copyWith(
                    color: AppColors.onBackground,
                    fontSize: 17,
                    fontWeight: FontWeight.bold,
                  ),
                ),
              ],
            ),
          ),
        ),
      ],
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

class _SupersetRowControl extends StatelessWidget {
  final String badge;
  final String name;
  final double load;
  final int reps;
  final void Function(double delta) onAdjustLoad;
  final void Function(int delta) onAdjustReps;
  final VoidCallback onOpenPlateCalc;

  const _SupersetRowControl({
    required this.badge,
    required this.name,
    required this.load,
    required this.reps,
    required this.onAdjustLoad,
    required this.onAdjustReps,
    required this.onOpenPlateCalc,
  });

  @override
  Widget build(BuildContext context) {
    final loadText = load % 1 == 0 ? load.toInt().toString() : load.toStringAsFixed(1);

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
                decoration: BoxDecoration(
                  color: AppColors.primary.withValues(alpha: 0.18),
                  borderRadius: BorderRadius.circular(5),
                ),
                child: Text(
                  badge,
                  style: AppTypography.labelSmall.copyWith(
                    color: AppColors.primary,
                    fontWeight: FontWeight.bold,
                    fontSize: 10,
                  ),
                ),
              ),
              const SizedBox(width: 6),
              Expanded(
                child: Text(
                  name,
                  style: AppTypography.labelLarge.copyWith(fontSize: 13),
                  overflow: TextOverflow.ellipsis,
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Row(
            children: [
              // Load A/B stepper
              Expanded(
                flex: 3,
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.centerLeft,
                  child: Row(
                    children: [
                      _QuickButton(
                        label: '-2.5',
                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 5),
                        onTap: () => onAdjustLoad(-2.5),
                      ),
                      const SizedBox(width: 6),
                      GestureDetector(
                        onTap: onOpenPlateCalc,
                        child: Text(
                          '$loadText kg',
                          style: AppTypography.titleMedium.copyWith(
                            fontWeight: FontWeight.bold,
                            fontSize: 15,
                          ),
                        ),
                      ),
                      const SizedBox(width: 6),
                      _QuickButton(
                        label: '+2.5',
                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 5),
                        onTap: () => onAdjustLoad(2.5),
                      ),
                    ],
                  ),
                ),
              ),
              const SizedBox(width: 8),
              // Reps A/B stepper
              Expanded(
                flex: 2,
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.centerRight,
                  child: Row(
                    children: [
                      _QuickButton(
                        label: '-1',
                        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
                        onTap: () => onAdjustReps(-1),
                      ),
                      const SizedBox(width: 6),
                      Text(
                        '$reps r',
                        style: AppTypography.titleMedium.copyWith(
                          fontWeight: FontWeight.bold,
                          fontSize: 15,
                        ),
                      ),
                      const SizedBox(width: 6),
                      _QuickButton(
                        label: '+1',
                        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
                        onTap: () => onAdjustReps(1),
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _QuickButton extends StatelessWidget {
  final String label;
  final VoidCallback onTap;
  final EdgeInsetsGeometry padding;

  const _QuickButton({
    required this.label,
    required this.onTap,
    this.padding = const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(8),
      child: Container(
        padding: padding,
        decoration: BoxDecoration(
          color: AppColors.surfaceContainerHigh,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: AppColors.outlineVariant.withValues(alpha: 0.6)),
        ),
        child: Text(
          label,
          style: AppTypography.labelSmall.copyWith(
            color: AppColors.onBackground,
            fontWeight: FontWeight.w700,
            fontSize: 13,
          ),
        ),
      ),
    );
  }
}

class _RpeChip extends StatelessWidget {
  final double value;
  final bool isSelected;
  final VoidCallback onTap;

  const _RpeChip({
    required this.value,
    required this.isSelected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(8),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
        decoration: BoxDecoration(
          color: isSelected
              ? AppColors.primaryContainer
              : AppColors.surfaceContainerHigh,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(
            color: isSelected ? AppColors.primary : AppColors.outlineVariant.withValues(alpha: 0.5),
          ),
        ),
        child: Text(
          value.toStringAsFixed(value == value.roundToDouble() ? 0 : 1),
          style: AppTypography.labelSmall.copyWith(
            color: isSelected ? AppColors.onBackground : AppColors.onSurfaceVariant,
            fontWeight: isSelected ? FontWeight.w700 : FontWeight.w500,
            fontSize: 12,
          ),
        ),
      ),
    );
  }
}
