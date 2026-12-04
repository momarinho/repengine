import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/database/app_database.dart';
import '../../../../core/network/server_config.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../sync/application/sync_engine.dart';
import '../controller/workout_execution_controller.dart';
import '../data/workout_repository.dart';
import '../domain/routine_model.dart';
import '../presentation/workout_history_screen.dart';
import 'widgets/abandon_workout_dialog.dart';
import 'widgets/compact_rest_timer_bar.dart';
import 'widgets/comparative_set_matrix.dart';
import 'widgets/debug_settings_drawer.dart';
import 'widgets/exercise_demo_sheet.dart';
import 'widgets/in_workout_edit_sheet.dart';
import 'widgets/player_adjust_controls.dart';
import 'widgets/routine_selector_view.dart';
import 'widgets/workout_summary_dialog.dart';

class WorkoutExecutionScreen extends ConsumerWidget {
  const WorkoutExecutionScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final activeSessionAsync = ref.watch(activeSessionStreamProvider);

    return activeSessionAsync.when(
      loading: () => const Scaffold(
        body: Center(child: CircularProgressIndicator()),
      ),
      error: (err, _) => Scaffold(
        body: Center(child: Text('Error: $err')),
      ),
      data: (session) {
        if (session == null) {
          return _HomeShellView(
            onStartWorkout: ({
              required workflowId,
              required sectionId,
              required sectionTitle,
            }) async {
              final repo = ref.read(workoutRepositoryProvider);
              final uniqueId = 'sess-${DateTime.now().millisecondsSinceEpoch}';
              ref.read(activeExerciseIndexProvider.notifier).state = 0;
              ref.read(activeSessionExercisesProvider.notifier).reset();
              await repo.startSession(
                clientId: uniqueId,
                workflowId: workflowId,
                sectionId: sectionId,
                sectionTitle: sectionTitle,
                startedAt: DateTime.now().toUtc(),
              );
            },
          );
        }

        return _ActiveWorkoutPlayerShell(session: session);
      },
    );
  }
}

/// Clean 3-tab Home shell shown when no workout is actively running:
/// Tab 0: Workout ("Today's Workout"), Tab 1: History, Tab 2: Settings.
class _HomeShellView extends ConsumerWidget {
  final Future<void> Function({
    required int workflowId,
    required String sectionId,
    required String sectionTitle,
  }) onStartWorkout;

  const _HomeShellView({required this.onStartWorkout});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final tabIndex = ref.watch(homeTabIndexProvider);
    final pendingSyncCount =
        ref.watch(pendingSyncCountStreamProvider).value ?? 0;
    final health = ref.watch(serverHealthProvider);
    final syncState = ref.watch(syncEngineProvider);

    final title = switch (tabIndex) {
      1 => 'History',
      2 => 'Settings',
      _ => 'RepEngine',
    };

    return Scaffold(
      backgroundColor: AppColors.background,
      endDrawer: const DebugSettingsDrawer(),
      appBar: AppBar(
        backgroundColor: AppColors.background,
        elevation: 0,
        titleSpacing: 20,
        title: Text(
          title,
          style: AppTypography.displayLarge.copyWith(fontSize: 26),
        ),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 16),
            child: GestureDetector(
              onTap: () => ref.read(homeTabIndexProvider.notifier).state = 2,
              child: _SubtleSyncDotPill(
                health: health,
                pendingCount: pendingSyncCount,
                isSyncing: syncState.status == SyncStatus.syncing,
              ),
            ),
          ),
        ],
      ),
      body: switch (tabIndex) {
        1 => const WorkoutHistoryContent(),
        2 => const DiagnosticsSettingsListView(),
        _ => RoutineSelectorView(onStartWorkout: onStartWorkout),
      },
      bottomNavigationBar: Container(
        decoration: const BoxDecoration(
          color: AppColors.background,
          border: Border(
            top: BorderSide(color: AppColors.surfaceContainerHighest, width: 1),
          ),
        ),
        child: NavigationBar(
          height: 64,
          backgroundColor: AppColors.background,
          indicatorColor: Colors.transparent,
          surfaceTintColor: Colors.transparent,
          selectedIndex: tabIndex,
          onDestinationSelected: (idx) {
            ref.read(homeTabIndexProvider.notifier).state = idx;
          },
          labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
          destinations: const [
            NavigationDestination(
              icon: Icon(Icons.fitness_center_rounded, color: AppColors.outline),
              selectedIcon: Icon(
                Icons.fitness_center_rounded,
                color: AppColors.primary,
              ),
              label: 'Workout',
            ),
            NavigationDestination(
              icon: Icon(Icons.history_rounded, color: AppColors.outline),
              selectedIcon: Icon(
                Icons.history_rounded,
                color: AppColors.primary,
              ),
              label: 'History',
            ),
            NavigationDestination(
              icon: Icon(Icons.tune_rounded, color: AppColors.outline),
              selectedIcon: Icon(
                Icons.tune_rounded,
                color: AppColors.primary,
              ),
              label: 'Settings',
            ),
          ],
        ),
      ),
    );
  }
}

/// Active workout player following the ultra-clean Strong/Hevy & Web Player UX.
class _ActiveWorkoutPlayerShell extends ConsumerStatefulWidget {
  final WorkoutSessionData session;

  const _ActiveWorkoutPlayerShell({required this.session});

  @override
  ConsumerState<_ActiveWorkoutPlayerShell> createState() =>
      _ActiveWorkoutPlayerShellState();
}

class _ActiveWorkoutPlayerShellState
    extends ConsumerState<_ActiveWorkoutPlayerShell> {
  Timer? _elapsedTicker;
  int _elapsedSeconds = 0;

  // Editable metrics synced to the current exercise & progression suggestion
  String? _inputSyncKey;
  double _load = 0.0;
  double _loadB = 0.0;
  int _reps = 5;
  int _repsB = 5;
  double _rpe = 8.0;
  int _timedDurationSec = 60;

  @override
  void initState() {
    super.initState();
    _syncElapsed();
    _elapsedTicker = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) _syncElapsed();
    });
  }

  void _syncElapsed() {
    final diff = DateTime.now()
        .toUtc()
        .difference(widget.session.startedAt.toUtc())
        .inSeconds;
    setState(() => _elapsedSeconds = diff < 0 ? 0 : diff);
  }

  @override
  void dispose() {
    _elapsedTicker?.cancel();
    super.dispose();
  }

  String _formatClock(int totalSec) {
    final mins = (totalSec ~/ 60).toString().padLeft(2, '0');
    final secs = (totalSec % 60).toString().padLeft(2, '0');
    return '$mins:$secs';
  }

  String _fmtLoadNum(double v) =>
      v % 1 == 0 ? v.toInt().toString() : v.toStringAsFixed(1);

  void _syncInputsIfNeeded({
    required RoutineExercise exercise,
    required ProgressionSuggestion suggestion,
    required int logCount,
  }) {
    final key =
        '${widget.session.clientId}_${exercise.blockClientId}_${logCount}_${suggestion.load}_${suggestion.loadB}_${suggestion.reps}_${suggestion.repsB}';
    if (_inputSyncKey == key) return;
    _inputSyncKey = key;
    _load = suggestion.load;
    _loadB = suggestion.loadB ?? exercise.targetLoadB ?? 0.0;
    _reps = suggestion.reps;
    _repsB = suggestion.repsB ??
        (exercise.isSuperset ? exercise.targetRepCountB : 5);
    _rpe = 8.0;
    _timedDurationSec = exercise.durationSeconds ?? 60;
  }

  @override
  Widget build(BuildContext context) {
    final session = widget.session;
    final routines =
        ref.watch(parsedRoutinesStreamProvider).value ?? [ParsedRoutine.defaultGzclp()];
    final routine = routines.firstWhere(
      (r) => r.id == session.workflowId,
      orElse: () => routines.first,
    );
    final section = routine.sections.firstWhere(
      (s) => s.id == session.sectionId,
      orElse: () => routine.sections.isNotEmpty
          ? routine.sections.first
          : ParsedRoutine.defaultGzclp().sections.first,
    );

    final baseExercises = section.exercises.isNotEmpty
        ? section.exercises
        : ParsedRoutine.defaultGzclp().sections.first.exercises;
    final exercisesNotifier = ref.read(activeSessionExercisesProvider.notifier);
    final customExercises = ref.watch(activeSessionExercisesProvider);
    final isMatchingSession =
        exercisesNotifier.currentSessionId == session.clientId;

    if (!isMatchingSession || customExercises == null) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (ref.read(activeSessionExercisesProvider.notifier).currentSessionId !=
            session.clientId) {
          ref
              .read(activeSessionExercisesProvider.notifier)
              .initialize(session.clientId, baseExercises);
        }
      });
    }

    final exercises = (isMatchingSession && customExercises != null)
        ? customExercises
        : baseExercises;
    final activeExIndex =
        ref.watch(activeExerciseIndexProvider).clamp(0, exercises.length - 1);
    final currentExercise = exercises[activeExIndex];

    final logs =
        ref.watch(activeSessionLogsStreamProvider(session.clientId)).value ?? [];
    final exerciseLogs = logs
        .where((l) => l.blockClientId == currentExercise.blockClientId)
        .toList();
    final completedSetsCount = exerciseLogs.length;
    final totalSets = currentExercise.sets > 0 ? currentExercise.sets : 3;
    final currentSetNumber = (completedSetsCount + 1).clamp(1, totalSets);
    final isExerciseDone = completedSetsCount >= totalSets;

    final Map<String, int> completedCountByBlock = {};
    int totalPrescribedSets = 0;
    int totalCompletedInRoutine = 0;
    for (final ex in exercises) {
      final exTotal = ex.sets > 0 ? ex.sets : 3;
      totalPrescribedSets += exTotal;
      final done = logs.where((l) => l.blockClientId == ex.blockClientId).length;
      completedCountByBlock[ex.blockClientId] = done;
      totalCompletedInRoutine += done.clamp(0, exTotal);
    }
    final workoutProgress = totalPrescribedSets > 0
        ? (totalCompletedInRoutine / totalPrescribedSets).clamp(0.0, 1.0)
        : 0.0;

    final allWorkoutDone = exercises.every((ex) {
      final exDone = completedCountByBlock[ex.blockClientId] ?? 0;
      final exTotal = ex.sets > 0 ? ex.sets : 3;
      return exDone >= exTotal;
    });

    final suggestion = ref.watch(
          progressionSuggestionProvider((
            blockClientId: currentExercise.blockClientId,
            sectionId: session.sectionId,
            sectionTitle: session.sectionTitle,
            logCount: logs.length,
            fallbackLoad: currentExercise.targetLoad,
            fallbackLoadB: currentExercise.targetLoadB,
            fallbackReps: currentExercise.targetRepCount,
            fallbackRepsB: currentExercise.isSuperset
                ? currentExercise.targetRepCountB
                : null,
            loadIncrement: currentExercise.progressionIncrement,
            progressionType: currentExercise.progressionType,
            minReps: currentExercise.progressionMinReps,
            maxReps: currentExercise.progressionMaxReps,
            isGraphResolved: currentExercise.isGraphResolved,
            atEquipmentCap: currentExercise.atEquipmentCap,
            formattedLoad: currentExercise.isSuperset
                ? currentExercise.formattedTargetLoad
                : null,
          )),
        ).value ??
        ProgressionSuggestion(
          load: currentExercise.targetLoad,
          loadB: currentExercise.targetLoadB,
          reps: currentExercise.targetRepCount,
          repsB: currentExercise.isSuperset
              ? currentExercise.targetRepCountB
              : null,
        );

    _syncInputsIfNeeded(
      exercise: currentExercise,
      suggestion: suggestion,
      logCount: logs.length,
    );

    final previousLogs = ref.watch(
          previousBlockLogsProvider((
            blockClientId: currentExercise.blockClientId,
            sectionId: session.sectionId,
            sectionTitle: session.sectionTitle,
            excludeSessionClientId: session.clientId,
          )),
        ).value ??
        [];

    final restTimer = ref.watch(restTimerProvider);

    void openQueueSheet() {
      showModalBottomSheet<void>(
        context: context,
        isScrollControlled: true,
        backgroundColor: AppColors.surfaceContainer,
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
        ),
        builder: (_) => ExerciseQueueSheet(
          sectionTitle: session.sectionTitle,
          exercises: exercises,
          activeIndex: activeExIndex,
          completedCountByBlock: completedCountByBlock,
          onSelectExercise: (idx) {
            ref.read(activeExerciseIndexProvider.notifier).state = idx;
          },
          onAddExercise: () {
            InWorkoutEditSheet.showAdd(
              context: context,
              onSave: (newEx) {
                ref.read(activeSessionExercisesProvider.notifier).addExercise(newEx);
                ref.read(activeExerciseIndexProvider.notifier).state =
                    exercises.length;
              },
            );
          },
          onSwapCurrent: () {
            InWorkoutEditSheet.showSwap(
              context: context,
              currentExercise: currentExercise,
              onSave: (updated) {
                ref
                    .read(activeSessionExercisesProvider.notifier)
                    .swapExercise(activeExIndex, updated);
              },
              onRemove: exercises.length > 1
                  ? () {
                      ref
                          .read(activeSessionExercisesProvider.notifier)
                          .removeExercise(activeExIndex);
                      if (activeExIndex >= exercises.length - 1) {
                        ref.read(activeExerciseIndexProvider.notifier).state =
                            (exercises.length - 2).clamp(0, 999);
                      }
                    }
                  : null,
            );
          },
        ),
      );
    }

    void openFinishDialog() {
      showDialog<void>(
        context: context,
        builder: (_) => WorkoutSummaryDialog(
          session: session,
          logs: logs,
          onConfirm: ({bool updateTemplate = false}) async {
            await _handleSessionCompletion(
              ref: ref,
              session: session,
              logs: logs,
              exercises: exercises,
              updateTemplate: updateTemplate,
            );
          },
          onAbandon: () async {
            await _handleSessionAbandonment(ref: ref, session: session);
          },
        ),
      );
    }

    Future<void> logCurrentEffort() async {
      HapticFeedback.mediumImpact();
      final repo = ref.read(workoutRepositoryProvider);
      final currentLogs =
          ref.read(activeSessionLogsStreamProvider(session.clientId)).value ??
              [];
      final nextIndex = currentLogs.length + 1;
      final logUniqueId = 'log-${DateTime.now().millisecondsSinceEpoch}';

      final String prescribedReps;
      final String prescribedLoad;
      final String actualReps;
      final String actualLoad;
      final String actualRpe;

      if (currentExercise.isTimed) {
        prescribedReps = '${currentExercise.durationSeconds ?? 60}s';
        prescribedLoad = '0';
        actualReps = '${_timedDurationSec}s';
        actualLoad = '0';
        actualRpe = '';
      } else if (currentExercise.isSuperset) {
        prescribedReps = currentExercise.reps;
        prescribedLoad =
            suggestion.displayText ?? currentExercise.formattedTargetLoad;
        actualReps = '$_reps / $_repsB';
        actualLoad = '${_fmtLoadNum(_load)} / ${_fmtLoadNum(_loadB)} kg';
        actualRpe = _rpe.toString();
      } else {
        prescribedReps = suggestion.reps.toString();
        prescribedLoad = suggestion.load.toString();
        actualReps = _reps.toString();
        actualLoad = _load.toString();
        actualRpe = _rpe.toString();
      }

      await repo.logSet(
        clientId: logUniqueId,
        sessionClientId: session.clientId,
        blockClientId: currentExercise.blockClientId,
        nodeTypeSlug: currentExercise.nodeTypeSlug,
        setIndex: nextIndex,
        prescribedReps: prescribedReps,
        prescribedLoad: prescribedLoad,
        actualReps: actualReps,
        actualLoad: actualLoad,
        actualRpe: actualRpe,
        completed: true,
        createdAt: DateTime.now().toUtc(),
      );

      if (currentExercise.restSeconds > 0) {
        ref
            .read(restTimerProvider.notifier)
            .start(seconds: currentExercise.restSeconds);
      }

      // Advance smoothly to next unfinished exercise if all sets of current block completed
      if (completedSetsCount + 1 >= totalSets) {
        final nextIdx = _findNextUnfinishedIndex(
          exercises: exercises,
          activeExIndex: activeExIndex,
          logs: currentLogs,
        );
        if (nextIdx != -1) {
          ref.read(activeExerciseIndexProvider.notifier).state = nextIdx;
        }
      }
    }

    int findNextUnfinishedOrNext() {
      final nextIdx = _findNextUnfinishedIndex(
        exercises: exercises,
        activeExIndex: activeExIndex,
        logs: logs,
      );
      if (nextIdx != -1) return nextIdx;
      return (activeExIndex + 1).clamp(0, exercises.length - 1);
    }

    final String primaryCtaLabel;
    final VoidCallback primaryCtaAction;
    if (allWorkoutDone && isExerciseDone) {
      primaryCtaLabel = 'FINISH WORKOUT';
      primaryCtaAction = openFinishDialog;
    } else if (isExerciseDone) {
      primaryCtaLabel = 'NEXT EXERCISE';
      primaryCtaAction = () {
        ref.read(activeExerciseIndexProvider.notifier).state =
            findNextUnfinishedOrNext();
      };
    } else if (currentExercise.isTimed) {
      primaryCtaLabel = 'LOG TIMED SET (${_formatClock(_timedDurationSec)})';
      primaryCtaAction = logCurrentEffort;
    } else if (currentExercise.isSuperset) {
      primaryCtaLabel = 'LOG SUPERSET';
      primaryCtaAction = logCurrentEffort;
    } else {
      primaryCtaLabel = 'LOG SET $currentSetNumber';
      primaryCtaAction = logCurrentEffort;
    }

    final shortDayLabel = session.sectionTitle.split(' - ').first.trim();

    return Scaffold(
      backgroundColor: AppColors.background,
      endDrawer: const DebugSettingsDrawer(),
      body: Column(
        children: [
          // 1. ULTRA-CLEAN STICKY HEADER + 3PX PROGRESS BAR
          SafeArea(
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
                        onPressed: () {
                          showDialog<void>(
                            context: context,
                            builder: (_) => AbandonWorkoutDialog(
                              sessionTitle: session.sectionTitle,
                              onConfirmAbandon: () async {
                                await _handleSessionAbandonment(
                                  ref: ref,
                                  session: session,
                                );
                              },
                            ),
                          );
                        },
                      ),
                      Flexible(
                        child: InkWell(
                          onTap: openQueueSheet,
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
                          _formatClock(_elapsedSeconds),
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
                        onPressed: openFinishDialog,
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
          ),

          // 2. MAIN SCROLLABLE PLAYER STAGE + FLOATING REST TIMER
          Expanded(
            child: Stack(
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
                            onPressed: () {
                              InWorkoutEditSheet.showSwap(
                                context: context,
                                currentExercise: currentExercise,
                                onSave: (updated) {
                                  ref
                                      .read(activeSessionExercisesProvider.notifier)
                                      .swapExercise(activeExIndex, updated);
                                },
                                onRemove: exercises.length > 1
                                    ? () {
                                        ref
                                            .read(activeSessionExercisesProvider
                                                .notifier)
                                            .removeExercise(activeExIndex);
                                        if (activeExIndex >=
                                            exercises.length - 1) {
                                          ref
                                              .read(activeExerciseIndexProvider
                                                  .notifier)
                                              .state = (exercises.length - 2)
                                                  .clamp(0, 999);
                                        }
                                      }
                                    : null,
                              );
                            },
                          ),
                        ],
                      ),
                      const SizedBox(height: 12),

                      if (!currentExercise.isSuperset &&
                          !currentExercise.isTimed) ...[
                        // Thin Context Strip
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 14,
                            vertical: 10,
                          ),
                          decoration: BoxDecoration(
                            color: AppColors.surfaceContainerLow,
                            borderRadius: BorderRadius.circular(12),
                            border: Border.all(
                              color: AppColors.surfaceContainerHighest,
                            ),
                          ),
                          child: Row(
                            mainAxisAlignment: MainAxisAlignment.spaceBetween,
                            children: [
                              Flexible(
                                child: Text(
                                  previousLogs.isNotEmpty
                                      ? 'Previous: ${previousLogs.first.actualReps} × ${previousLogs.first.actualLoad.replaceAll(' kg', '')} kg'
                                      : 'Previous: 1st session',
                                  style: const TextStyle(
                                    fontSize: 12,
                                    color: AppColors.onSurfaceVariant,
                                  ),
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                ),
                              ),
                              const SizedBox(width: 8),
                              Text(
                                'Target: ${suggestion.reps} × ${_fmtLoadNum(suggestion.load)} kg',
                                style: const TextStyle(
                                  fontSize: 12,
                                  fontWeight: FontWeight.w700,
                                  color: AppColors.onSurface,
                                ),
                              ),
                            ],
                          ),
                        ),
                        const SizedBox(height: 14),

                        // Comparative Set Matrix
                        ComparativeSetMatrix(
                          totalSets: totalSets,
                          completedLogs: exerciseLogs,
                          previousLogs: previousLogs,
                          targetReps: suggestion.reps.toString(),
                          targetLoadLabel: _fmtLoadNum(suggestion.load),
                        ),
                      ] else if (currentExercise.isTimed &&
                          exerciseLogs.isNotEmpty) ...[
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
                          load: _load,
                          loadB: _loadB,
                          reps: _reps,
                          repsB: _repsB,
                          rpe: _rpe,
                          timedSeconds: _timedDurationSec,
                          onLoadChanged: (v) => setState(() => _load = v),
                          onLoadBChanged: (v) => setState(() => _loadB = v),
                          onRepsChanged: (v) => setState(() => _reps = v),
                          onRepsBChanged: (v) => setState(() => _repsB = v),
                          onRpeChanged: (v) => setState(() => _rpe = v),
                          onTimedSecondsChanged: (v) =>
                              setState(() => _timedDurationSec = v),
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
                      key: ValueKey('rest_${restTimer.durationSeconds}_${logs.length}'),
                      totalSeconds: restTimer.durationSeconds,
                      subtitle: isExerciseDone
                          ? 'Up next: Next exercise'
                          : 'Up next: Set $currentSetNumber',
                      onFinished: () =>
                          ref.read(restTimerProvider.notifier).stop(),
                      onDismissed: () =>
                          ref.read(restTimerProvider.notifier).stop(),
                    ),
                  ),
              ],
            ),
          ),

          // 3. FIXED CLEAN BOTTOM BAR: [<] [Queue] [LOG SET] [>]
          Container(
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
                      onPressed: () {
                        ref.read(activeExerciseIndexProvider.notifier).state =
                            activeExIndex - 1;
                      },
                    ),
                    const SizedBox(width: 8),
                    _PlayerNavIconButton(
                      icon: Icons.format_list_bulleted_rounded,
                      tooltip: 'Exercise queue',
                      enabled: true,
                      onPressed: openQueueSheet,
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: SizedBox(
                        height: 48,
                        child: ElevatedButton.icon(
                          key: const Key('player_primary_cta'),
                          onPressed: primaryCtaAction,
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
                      enabled: activeExIndex < exercises.length - 1,
                      onPressed: () {
                        ref.read(activeExerciseIndexProvider.notifier).state =
                            activeExIndex + 1;
                      },
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  int _findNextUnfinishedIndex({
    required List<RoutineExercise> exercises,
    required int activeExIndex,
    required List<WorkoutSetLogData> logs,
  }) {
    for (var i = activeExIndex + 1; i < exercises.length; i++) {
      final done =
          logs.where((l) => l.blockClientId == exercises[i].blockClientId).length;
      final total = exercises[i].sets > 0 ? exercises[i].sets : 3;
      if (done < total) return i;
    }
    for (var i = 0; i < activeExIndex; i++) {
      final done =
          logs.where((l) => l.blockClientId == exercises[i].blockClientId).length;
      final total = exercises[i].sets > 0 ? exercises[i].sets : 3;
      if (done < total) return i;
    }
    return -1;
  }
}

class _PlayerNavIconButton extends StatelessWidget {
  final IconData icon;
  final String tooltip;
  final bool enabled;
  final VoidCallback onPressed;

  const _PlayerNavIconButton({
    required this.icon,
    required this.tooltip,
    required this.enabled,
    required this.onPressed,
  });

  @override
  Widget build(BuildContext context) {
    return Tooltip(
      message: tooltip,
      child: Material(
        color: AppColors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(12),
        child: InkWell(
          onTap: enabled ? onPressed : null,
          borderRadius: BorderRadius.circular(12),
          child: Container(
            width: 46,
            height: 46,
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: AppColors.surfaceContainerHighest,
              ),
            ),
            child: Icon(
              icon,
              size: 22,
              color: enabled
                  ? AppColors.onSurface
                  : AppColors.outline.withValues(alpha: 0.35),
            ),
          ),
        ),
      ),
    );
  }
}

class _SubtleSyncDotPill extends StatelessWidget {
  final ServerConnectionState health;
  final int pendingCount;
  final bool isSyncing;

  const _SubtleSyncDotPill({
    required this.health,
    required this.pendingCount,
    required this.isSyncing,
  });

  @override
  Widget build(BuildContext context) {
    final (Color dotColor, String label) = () {
      if (isSyncing) return (AppColors.secondary, 'Syncing...');
      if (health.state == ConnectionStateEnum.checking) {
        return (AppColors.secondary, 'Checking...');
      }
      if (health.state == ConnectionStateEnum.offline) {
        if (pendingCount > 0) {
          return (const Color(0xFFE6C384), '$pendingCount pending');
        }
        return (AppColors.outline, 'Offline');
      }
      if (pendingCount > 0) {
        return (AppColors.tertiary, '$pendingCount pending');
      }
      return (AppColors.success, 'Synced');
    }();

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: AppColors.surfaceContainerHighest),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            width: 8,
            height: 8,
            decoration: BoxDecoration(
              color: dotColor,
              shape: BoxShape.circle,
            ),
          ),
          const SizedBox(width: 7),
          Text(
            label,
            style: const TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: AppColors.onSurface,
            ),
          ),
        ],
      ),
    );
  }
}

Future<void> _handleSessionCompletion({
  required WidgetRef ref,
  required WorkoutSessionData session,
  required List<WorkoutSetLogData> logs,
  required List<RoutineExercise> exercises,
  bool updateTemplate = false,
}) async {
  final repo = ref.read(workoutRepositoryProvider);
  if (updateTemplate) {
    final updated = exercises.map((ex) {
      final exLogs =
          logs.where((l) => l.blockClientId == ex.blockClientId && l.completed).toList();
      if (exLogs.isEmpty) return ex;
      final maxLoad = exLogs
          .map((l) => double.tryParse(l.actualLoad) ?? 0.0)
          .reduce((a, b) => a > b ? a : b);
      final lastReps = exLogs.last.actualReps;
      return RoutineExercise(
        blockClientId: ex.blockClientId,
        nodeTypeSlug: ex.nodeTypeSlug,
        name: ex.name,
        sets: ex.sets,
        reps: lastReps.isNotEmpty ? lastReps : ex.reps,
        targetLoad: maxLoad > 0 ? maxLoad : ex.targetLoad,
        restSeconds: ex.restSeconds,
      );
    }).toList();

    await repo.updateRoutineSectionExercises(
      routineId: session.workflowId,
      sectionId: session.sectionId,
      updatedExercises: updated,
    );
  }
  await repo.completeSession(session.clientId);
  ref.read(restTimerProvider.notifier).stop();
  ref.read(activeSessionExercisesProvider.notifier).reset();
  ref.read(activeExerciseIndexProvider.notifier).state = 0;
}

Future<void> _handleSessionAbandonment({
  required WidgetRef ref,
  required WorkoutSessionData session,
}) async {
  await ref.read(workoutRepositoryProvider).abandonSession(session.clientId);
  ref.read(restTimerProvider.notifier).stop();
  ref.read(activeSessionExercisesProvider.notifier).reset();
  ref.read(activeExerciseIndexProvider.notifier).state = 0;
}
