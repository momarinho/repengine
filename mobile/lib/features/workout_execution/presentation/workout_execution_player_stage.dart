part of 'workout_execution_screen.dart';

class _PlayerStickyHeader extends StatelessWidget {
  final String shortDayLabel;
  final String sessionTitle;
  final int elapsedSeconds;
  final double workoutProgress;
  final String Function(int) formatClock;
  final VoidCallback onAbandon;
  final VoidCallback onOpenQueue;
  final VoidCallback onOpenFinish;

  const _PlayerStickyHeader({
    required this.shortDayLabel,
    required this.sessionTitle,
    required this.elapsedSeconds,
    required this.workoutProgress,
    required this.formatClock,
    required this.onAbandon,
    required this.onOpenQueue,
    required this.onOpenFinish,
  });

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      bottom: false,
      child: Column(
        children: [
          Padding(
            padding: const EdgeInsets.symmetric(
              horizontal: 8,
              vertical: 6,
            ),
            child: Row(
              children: [
                IconButton(
                  tooltip: 'Abandon Workout',
                  icon: const Icon(
                    Icons.arrow_back_rounded,
                    color: AppColors.onSurface,
                  ),
                  onPressed: onAbandon,
                ),
                Flexible(
                  child: InkWell(
                    onTap: onOpenQueue,
                    borderRadius: BorderRadius.circular(10),
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 10,
                        vertical: 6,
                      ),
                      decoration: BoxDecoration(
                        color: AppColors.surfaceContainer,
                        borderRadius: BorderRadius.circular(10),
                        border: Border.all(
                          color: AppColors.surfaceContainerHighest,
                        ),
                      ),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Flexible(
                            child: Text(
                              shortDayLabel,
                              style: const TextStyle(
                                fontSize: 13,
                                fontWeight: FontWeight.w700,
                                color: AppColors.onSurface,
                              ),
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                            ),
                          ),
                          const SizedBox(width: 2),
                          const Icon(
                            Icons.arrow_drop_down_rounded,
                            size: 18,
                            color: AppColors.outline,
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
                const Spacer(),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 10,
                    vertical: 5,
                  ),
                  decoration: BoxDecoration(
                    color: AppColors.surfaceContainer,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Text(
                    formatClock(elapsedSeconds),
                    style: const TextStyle(
                      fontSize: 13,
                      fontWeight: FontWeight.w700,
                      color: AppColors.onSurface,
                      fontFeatures: [FontFeature.tabularFigures()],
                    ),
                  ),
                ),
                const SizedBox(width: 6),
                TextButton(
                  onPressed: onOpenFinish,
                  style: TextButton.styleFrom(
                    foregroundColor: AppColors.primary,
                    padding: const EdgeInsets.symmetric(horizontal: 10),
                  ),
                  child: const Text(
                    'Finish',
                    style: TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
              ],
            ),
          ),
          LinearProgressIndicator(
            value: workoutProgress,
            minHeight: 3,
            backgroundColor: AppColors.surfaceContainerLowest,
            color: AppColors.primary,
          ),
        ],
      ),
    );
  }
}

class _PlayerExerciseStage extends StatelessWidget {
  final RoutineExercise currentExercise;
  final int totalSets;
  final int currentSetNumber;
  final bool isExerciseDone;
  final List<WorkoutSetLogData> exerciseLogs;
  final List<WorkoutSetLogData> previousLogs;
  final ProgressionSuggestion suggestion;
  final int totalLogCount;
  final RestTimerState restTimer;
  final double load;
  final double loadB;
  final int reps;
  final int repsB;
  final double rpe;
  final int timedDurationSec;
  final String Function(double) fmtLoadNum;
  final ValueChanged<double> onLoadChanged;
  final ValueChanged<double> onLoadBChanged;
  final ValueChanged<int> onRepsChanged;
  final ValueChanged<int> onRepsBChanged;
  final ValueChanged<double> onRpeChanged;
  final ValueChanged<int> onTimedSecondsChanged;
  final VoidCallback onSwapExercise;
  final VoidCallback onStopRestTimer;

  const _PlayerExerciseStage({
    required this.currentExercise,
    required this.totalSets,
    required this.currentSetNumber,
    required this.isExerciseDone,
    required this.exerciseLogs,
    required this.previousLogs,
    required this.suggestion,
    required this.totalLogCount,
    required this.restTimer,
    required this.load,
    required this.loadB,
    required this.reps,
    required this.repsB,
    required this.rpe,
    required this.timedDurationSec,
    required this.fmtLoadNum,
    required this.onLoadChanged,
    required this.onLoadBChanged,
    required this.onRepsChanged,
    required this.onRepsBChanged,
    required this.onRpeChanged,
    required this.onTimedSecondsChanged,
    required this.onSwapExercise,
    required this.onStopRestTimer,
  });

  String _formatPrevEntry(WorkoutSetLogData log) {
    if (currentExercise.isTimed) {
      return log.actualReps.isNotEmpty ? log.actualReps : '—';
    }
    final reps = log.actualReps.isNotEmpty ? log.actualReps : log.prescribedReps;
    final rawLoad =
        (log.actualLoad.isNotEmpty ? log.actualLoad : log.prescribedLoad)
            .replaceAll(' kg', '')
            .trim();
    if (rawLoad.isEmpty || rawLoad == '0') {
      return '$reps × BW';
    }
    return '$reps × $rawLoad kg';
  }

  String _formatPrevStripText() {
    if (previousLogs.isEmpty) return 'Previous: 1st session';
    final currentIdx = exerciseLogs.length;
    final matched = currentIdx < previousLogs.length
        ? previousLogs[currentIdx]
        : previousLogs.last;
    final setLabel =
        currentIdx < previousLogs.length ? ' (S${currentIdx + 1})' : '';
    return 'Prev$setLabel: ${_formatPrevEntry(matched)}';
  }

  String _formatTargetStripText() {
    if (currentExercise.isTimed) {
      return 'Target: ${currentExercise.formattedTargetDuration}';
    }
    if (currentExercise.isSuperset) {
      final loadLabel =
          currentExercise.formattedTargetLoad.replaceAll(' kg', '').trim();
      return 'Target: ${currentExercise.reps}${loadLabel.isNotEmpty ? ' × $loadLabel kg' : ''}';
    }
    return 'Target: ${suggestion.reps} × ${fmtLoadNum(suggestion.load)} kg';
  }

  Widget _buildContextStrip() {
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: 14,
        vertical: 10,
      ),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: currentExercise.atEquipmentCap
              ? AppColors.warning.withValues(alpha: 0.45)
              : AppColors.surfaceContainerHighest,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Flexible(
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      Icons.history_rounded,
                      size: 14,
                      color: previousLogs.isNotEmpty
                          ? AppColors.tertiary
                          : AppColors.outline,
                    ),
                    const SizedBox(width: 5),
                    Flexible(
                      child: Text(
                        _formatPrevStripText(),
                        style: const TextStyle(
                          fontSize: 12,
                          color: AppColors.onSurfaceVariant,
                          fontWeight: FontWeight.w600,
                        ),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 8),
              Flexible(
                child: Text(
                  _formatTargetStripText(),
                  style: const TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w700,
                    color: AppColors.onSurface,
                  ),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
            ],
          ),
          if (currentExercise.atEquipmentCap) ...[
            const SizedBox(height: 6),
            const Row(
              children: [
                Icon(
                  Icons.fitness_center_rounded,
                  size: 12,
                  color: AppColors.warning,
                ),
                SizedBox(width: 5),
                Expanded(
                  child: Text(
                    'Max load reached — beat previous reps or add sets/tempo',
                    style: TextStyle(
                      fontSize: 11,
                      fontWeight: FontWeight.w600,
                      color: AppColors.warning,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Stack(
      children: [
        SingleChildScrollView(
          padding: EdgeInsets.fromLTRB(
            18,
            16,
            18,
            restTimer.isActive ? 92 : 24,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Metadata row: SET X OF Y / SUPERSET pill | Demo + Rest + Swap
              Row(
                children: [
                  if (currentExercise.isSuperset)
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 10,
                        vertical: 4,
                      ),
                      decoration: BoxDecoration(
                        color: AppColors.secondary,
                        borderRadius: BorderRadius.circular(999),
                      ),
                      child: Text(
                        isExerciseDone
                            ? 'SUPERSET · DONE'
                            : 'SUPERSET · SET $currentSetNumber OF $totalSets',
                        style: const TextStyle(
                          fontSize: 10,
                          fontWeight: FontWeight.w800,
                          color: AppColors.onSecondary,
                          letterSpacing: 0.6,
                        ),
                      ),
                    )
                  else
                    Text(
                      currentExercise.isTimed
                          ? (isExerciseDone
                              ? 'COMPLETED'
                              : 'TIMED EFFORT')
                          : (isExerciseDone
                              ? 'COMPLETED · $totalSets OF $totalSets'
                              : 'SET $currentSetNumber OF $totalSets'),
                      style: AppTypography.labelSmall.copyWith(
                        color: isExerciseDone
                            ? AppColors.success
                            : AppColors.tertiary,
                        fontSize: 12,
                        fontWeight: FontWeight.w800,
                        letterSpacing: 1.0,
                      ),
                    ),
                  const Spacer(),
                  InkWell(
                    key: const Key('hud_demo_btn'),
                    onTap: () => ExerciseDemoSheet.showForExercise(
                      context,
                      currentExercise,
                    ),
                    borderRadius: BorderRadius.circular(999),
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 10,
                        vertical: 4,
                      ),
                      decoration: BoxDecoration(
                        color: AppColors.surfaceContainer,
                        borderRadius: BorderRadius.circular(999),
                        border: Border.all(
                          color: AppColors.surfaceContainerHighest,
                        ),
                      ),
                      child: const Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Icon(
                            Icons.menu_book_outlined,
                            size: 13,
                            color: AppColors.tertiary,
                          ),
                          SizedBox(width: 5),
                          Text(
                            'Demo',
                            style: TextStyle(
                              fontSize: 11,
                              fontWeight: FontWeight.w700,
                              color: AppColors.onSurface,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Text(
                    '${currentExercise.restSeconds}s rest',
                    style: AppTypography.labelSmall.copyWith(
                      color: AppColors.outline,
                      fontSize: 12,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 8),

              // Exercise Title + subtle Swap button
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Text(
                      currentExercise.name,
                      style: AppTypography.displayLarge.copyWith(
                        fontSize: 24,
                        height: 1.15,
                      ),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  IconButton(
                    icon: const Icon(
                      Icons.swap_horiz_rounded,
                      size: 20,
                      color: AppColors.outline,
                    ),
                    tooltip: 'Swap Exercise',
                    padding: EdgeInsets.zero,
                    constraints: const BoxConstraints(
                      minWidth: 32,
                      minHeight: 32,
                    ),
                    onPressed: onSwapExercise,
                  ),
                ],
              ),
              const SizedBox(height: 12),

              _buildContextStrip(),
              const SizedBox(height: 14),

              if (!currentExercise.isSuperset &&
                  !currentExercise.isTimed) ...[
                // Comparative Set Matrix
                ComparativeSetMatrix(
                  totalSets: totalSets,
                  completedLogs: exerciseLogs,
                  previousLogs: previousLogs,
                  targetReps: suggestion.reps.toString(),
                  targetLoadLabel: fmtLoadNum(suggestion.load),
                ),
              ] else if (currentExercise.isSuperset) ...[
                ComparativeSetMatrix(
                  totalSets: totalSets,
                  completedLogs: exerciseLogs,
                  previousLogs: previousLogs,
                  targetReps: currentExercise.reps,
                  targetLoadLabel: currentExercise.formattedTargetLoad,
                ),
              ] else if (currentExercise.isTimed &&
                  (exerciseLogs.isNotEmpty || previousLogs.isNotEmpty)) ...[
                ComparativeSetMatrix(
                  totalSets: totalSets,
                  completedLogs: exerciseLogs,
                  previousLogs: previousLogs,
                  targetReps: '',
                  targetLoadLabel: '',
                  isTimed: true,
                  formattedDuration:
                      currentExercise.formattedTargetDuration,
                ),
              ],

              if (!isExerciseDone) ...[
                const SizedBox(height: 16),
                PlayerAdjustControls(
                  isTimed: currentExercise.isTimed,
                  isSuperset: currentExercise.isSuperset,
                  exerciseAName:
                      currentExercise.exerciseAName ?? 'Exercise A',
                  exerciseBName:
                      currentExercise.exerciseBName ?? 'Exercise B',
                  targetRepsA: currentExercise.reps.split('/').first.trim(),
                  targetRepsB: currentExercise.reps.contains('/')
                      ? currentExercise.reps.split('/')[1].trim()
                      : currentExercise.targetRepCountB.toString(),
                  targetLoadA: currentExercise.targetLoad,
                  targetLoadB: currentExercise.targetLoadB ?? 0.0,
                  load: load,
                  loadB: loadB,
                  reps: reps,
                  repsB: repsB,
                  rpe: rpe,
                  timedSeconds: timedDurationSec,
                  onLoadChanged: onLoadChanged,
                  onLoadBChanged: onLoadBChanged,
                  onRepsChanged: onRepsChanged,
                  onRepsBChanged: onRepsBChanged,
                  onRpeChanged: onRpeChanged,
                  onTimedSecondsChanged: onTimedSecondsChanged,
                ),
              ],

              if (currentExercise.isSuperset &&
                  exerciseLogs.isNotEmpty) ...[
                const SizedBox(height: 12),
                Center(
                  child: Text(
                    'Set ${exerciseLogs.length} logged: ${exerciseLogs.last.actualLoad} · ${exerciseLogs.last.actualReps} reps ✓',
                    style: const TextStyle(
                      fontSize: 12,
                      color: AppColors.tertiary,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),

        if (restTimer.isActive)
          Positioned(
            left: 16,
            right: 16,
            bottom: 10,
            child: CompactRestTimerBar(
              key: ValueKey('rest_${restTimer.durationSeconds}_$totalLogCount'),
              totalSeconds: restTimer.durationSeconds,
              subtitle: isExerciseDone
                  ? 'Up next: Next exercise'
                  : 'Up next: Set $currentSetNumber',
              onFinished: onStopRestTimer,
              onDismissed: onStopRestTimer,
            ),
          ),
      ],
    );
  }
}

class _PlayerBottomActionBar extends StatelessWidget {
  final int activeExIndex;
  final int exerciseCount;
  final bool isExerciseDone;
  final bool allWorkoutDone;
  final String primaryCtaLabel;
  final VoidCallback onPrevious;
  final VoidCallback onNext;
  final VoidCallback onOpenQueue;
  final VoidCallback onPrimaryAction;

  const _PlayerBottomActionBar({
    required this.activeExIndex,
    required this.exerciseCount,
    required this.isExerciseDone,
    required this.allWorkoutDone,
    required this.primaryCtaLabel,
    required this.onPrevious,
    required this.onNext,
    required this.onOpenQueue,
    required this.onPrimaryAction,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: const BoxDecoration(
        color: AppColors.background,
        border: Border(
          top: BorderSide(
            color: AppColors.surfaceContainerHighest,
            width: 1,
          ),
        ),
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(14, 10, 14, 10),
          child: Row(
            children: [
              _PlayerNavIconButton(
                icon: Icons.chevron_left_rounded,
                tooltip: 'Previous exercise',
                enabled: activeExIndex > 0,
                onPressed: onPrevious,
              ),
              const SizedBox(width: 8),
              _PlayerNavIconButton(
                icon: Icons.format_list_bulleted_rounded,
                tooltip: 'Exercise queue',
                enabled: true,
                onPressed: onOpenQueue,
              ),
              const SizedBox(width: 10),
              Expanded(
                child: SizedBox(
                  height: 48,
                  child: ElevatedButton.icon(
                    key: const Key('player_primary_cta'),
                    onPressed: onPrimaryAction,
                    icon: Icon(
                      isExerciseDone && !allWorkoutDone
                          ? Icons.arrow_forward_rounded
                          : Icons.check_rounded,
                      size: 20,
                    ),
                    label: Text(
                      primaryCtaLabel,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        fontSize: 14,
                        fontWeight: FontWeight.w800,
                        letterSpacing: 0.4,
                      ),
                    ),
                    style: ElevatedButton.styleFrom(
                      backgroundColor: AppColors.primary,
                      foregroundColor: AppColors.onPrimary,
                      elevation: 0,
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(14),
                      ),
                    ),
                  ),
                ),
              ),
              const SizedBox(width: 10),
              _PlayerNavIconButton(
                icon: Icons.chevron_right_rounded,
                tooltip: 'Next exercise',
                enabled: activeExIndex < exerciseCount - 1,
                onPressed: onNext,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
