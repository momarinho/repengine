part of 'thumb_zone_pad.dart';

extension _ThumbZonePadModes on _ThumbZonePadState {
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
}
