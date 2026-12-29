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

part 'workout_execution_home.dart';
part 'workout_execution_player_stage.dart';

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
            workflowId: session.workflowId,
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
          _PlayerStickyHeader(
            shortDayLabel: shortDayLabel,
            sessionTitle: session.sectionTitle,
            elapsedSeconds: _elapsedSeconds,
            workoutProgress: workoutProgress,
            formatClock: _formatClock,
            onAbandon: () {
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
            onOpenQueue: openQueueSheet,
            onOpenFinish: openFinishDialog,
          ),
          Expanded(
            child: _PlayerExerciseStage(
              currentExercise: currentExercise,
              totalSets: totalSets,
              currentSetNumber: currentSetNumber,
              isExerciseDone: isExerciseDone,
              exerciseLogs: exerciseLogs,
              previousLogs: previousLogs,
              suggestion: suggestion,
              totalLogCount: logs.length,
              restTimer: restTimer,
              load: _load,
              loadB: _loadB,
              reps: _reps,
              repsB: _repsB,
              rpe: _rpe,
              timedDurationSec: _timedDurationSec,
              fmtLoadNum: _fmtLoadNum,
              onLoadChanged: (v) => setState(() => _load = v),
              onLoadBChanged: (v) => setState(() => _loadB = v),
              onRepsChanged: (v) => setState(() => _reps = v),
              onRepsBChanged: (v) => setState(() => _repsB = v),
              onRpeChanged: (v) => setState(() => _rpe = v),
              onTimedSecondsChanged: (v) =>
                  setState(() => _timedDurationSec = v),
              onSwapExercise: () {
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
                            ref
                                .read(activeExerciseIndexProvider.notifier)
                                .state = (exercises.length - 2).clamp(0, 999);
                          }
                        }
                      : null,
                );
              },
              onStopRestTimer: () =>
                  ref.read(restTimerProvider.notifier).stop(),
            ),
          ),
          _PlayerBottomActionBar(
            activeExIndex: activeExIndex,
            exerciseCount: exercises.length,
            isExerciseDone: isExerciseDone,
            allWorkoutDone: allWorkoutDone,
            primaryCtaLabel: primaryCtaLabel,
            onPrevious: () {
              ref.read(activeExerciseIndexProvider.notifier).state =
                  activeExIndex - 1;
            },
            onNext: () {
              ref.read(activeExerciseIndexProvider.notifier).state =
                  activeExIndex + 1;
            },
            onOpenQueue: openQueueSheet,
            onPrimaryAction: primaryCtaAction,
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
