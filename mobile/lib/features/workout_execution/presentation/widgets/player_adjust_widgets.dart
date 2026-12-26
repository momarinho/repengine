part of 'player_adjust_controls.dart';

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
