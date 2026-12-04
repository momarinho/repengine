import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/database/app_database.dart';
import '../../../../core/network/server_config.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../sync/application/sync_engine.dart';
import '../../auth/data/auth_repository.dart';
import '../../auth/presentation/athlete_auth_screen.dart';
import '../controller/workout_execution_controller.dart';
import '../data/workout_repository.dart';
import '../domain/routine_model.dart';
import 'widgets/abandon_workout_dialog.dart';
import 'widgets/circular_rest_timer.dart';
import 'widgets/debug_settings_drawer.dart';
import 'widgets/exercise_completed_pad.dart';
import 'widgets/exercise_demo_sheet.dart';
import 'widgets/in_workout_edit_sheet.dart';
import 'widgets/plate_calculator_sheet.dart';
import 'widgets/routine_selector_view.dart';
import 'widgets/set_log_card.dart';
import 'widgets/thumb_zone_pad.dart';
import 'widgets/workout_summary_dialog.dart';
import 'workout_history_screen.dart';

class WorkoutExecutionScreen extends ConsumerWidget {
  const WorkoutExecutionScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final activeSessionAsync = ref.watch(activeSessionStreamProvider);
    final pendingSyncCount = ref.watch(pendingSyncCountStreamProvider).value ?? 0;
    final restTimer = ref.watch(restTimerProvider);
    final health = ref.watch(serverHealthProvider);
    final syncState = ref.watch(syncEngineProvider);
    final authState = ref.watch(authStateProvider);

    return Scaffold(
      endDrawer: const DebugSettingsDrawer(),
      appBar: AppBar(
        titleSpacing: 12,
        title: Builder(
          builder: (context) => GestureDetector(
            onDoubleTap: () => Scaffold.of(context).openEndDrawer(),
            child: const FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: Text('RepEngine HUD'),
            ),
          ),
        ),
        actions: [
          Builder(
            builder: (context) => GestureDetector(
              onTap: () => Scaffold.of(context).openEndDrawer(),
              child: _CloudSyncBadge(
                health: health,
                pendingCount: pendingSyncCount,
                isSyncing: syncState.status == SyncStatus.syncing,
              ),
            ),
          ),
          IconButton(
            icon: const Icon(Icons.calculate_rounded, size: 19),
            tooltip: 'Plate Calculator',
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 34, minHeight: 34),
            onPressed: () => PlateCalculatorSheet.show(context, 100.0),
          ),
          IconButton(
            icon: const Icon(Icons.history_rounded, size: 20),
            tooltip: 'Workout History',
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 34, minHeight: 34),
            onPressed: () {
              Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => const WorkoutHistoryScreen()),
              );
            },
          ),
          IconButton(
            icon: Icon(
              authState.isAuthenticated ? Icons.account_circle : Icons.account_circle_outlined,
              size: 20,
              color: authState.isAuthenticated ? AppColors.primary : AppColors.onSurfaceVariant,
            ),
            tooltip: authState.isAuthenticated ? 'Athlete Profile (${authState.email})' : 'Log In / Account',
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 34, minHeight: 34),
            onPressed: () {
              Navigator.of(context).push(
                MaterialPageRoute(builder: (_) => const AthleteAuthScreen()),
              );
            },
          ),
          Builder(
            builder: (context) => IconButton(
              icon: const Icon(Icons.tune_rounded, size: 19),
              tooltip: 'Diagnostics & Network',
              padding: EdgeInsets.zero,
              constraints: const BoxConstraints(minWidth: 34, minHeight: 34),
              onPressed: () => Scaffold.of(context).openEndDrawer(),
            ),
          ),
          const SizedBox(width: 6),
        ],
      ),
      body: activeSessionAsync.when(
        data: (session) {
          if (session == null) {
            return RoutineSelectorView(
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

          final routines = ref.watch(parsedRoutinesStreamProvider).value ?? [ParsedRoutine.defaultGzclp()];
          final routine = routines.firstWhere(
            (r) => r.id == session.workflowId,
            orElse: () => routines.first,
          );
          final section = routine.sections.firstWhere(
            (s) => s.id == session.sectionId,
            orElse: () => routine.sections.isNotEmpty ? routine.sections.first : ParsedRoutine.defaultGzclp().sections.first,
          );
          final baseExercises = section.exercises;
          final notifier = ref.read(activeSessionExercisesProvider.notifier);
          final customExercises = ref.watch(activeSessionExercisesProvider);
          final bool isMatchingSession = notifier.currentSessionId == session.clientId;

          if (!isMatchingSession || customExercises == null) {
            WidgetsBinding.instance.addPostFrameCallback((_) {
              if (ref.read(activeSessionExercisesProvider.notifier).currentSessionId != session.clientId) {
                ref.read(activeSessionExercisesProvider.notifier).initialize(session.clientId, baseExercises);
              }
            });
          }
          final exercises = (isMatchingSession && customExercises != null)
              ? customExercises
              : baseExercises;
          final activeExIndex = (ref.watch(activeExerciseIndexProvider)).clamp(0, exercises.length - 1).toInt();

          return Stack(
            children: [
              // Active session sets viewer
              _ActiveSessionContent(
                session: session,
                exercises: exercises,
                activeExerciseIndex: activeExIndex,
              ),

              // Circular rest timer overlay if active
              if (restTimer.isActive)
                Positioned(
                  top: 20,
                  left: 20,
                  right: 20,
                  child: CircularRestTimerWidget(
                    totalSeconds: restTimer.durationSeconds,
                    onFinished: () {
                      ref.read(restTimerProvider.notifier).stop();
                    },
                    onDismissed: () {
                      ref.read(restTimerProvider.notifier).stop();
                    },
                  ),
                ),
            ],
          );
        },
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (err, _) => Center(child: Text('Error: $err')),
      ),
      bottomNavigationBar: activeSessionAsync.maybeWhen(
        data: (session) {
          if (session == null) return null;
          final routines = ref.watch(parsedRoutinesStreamProvider).value ?? [ParsedRoutine.defaultGzclp()];
          final routine = routines.firstWhere(
            (r) => r.id == session.workflowId,
            orElse: () => routines.first,
          );
          final section = routine.sections.firstWhere(
            (s) => s.id == session.sectionId,
            orElse: () => routine.sections.isNotEmpty ? routine.sections.first : ParsedRoutine.defaultGzclp().sections.first,
          );
          final notifier = ref.read(activeSessionExercisesProvider.notifier);
          final customExercises = ref.watch(activeSessionExercisesProvider);
          final bool isMatchingSession = notifier.currentSessionId == session.clientId;
          final exercises = (isMatchingSession && customExercises != null)
              ? customExercises
              : (section.exercises.isNotEmpty
                  ? section.exercises
                  : ParsedRoutine.defaultGzclp().sections.first.exercises);
          final activeExIndex = ref.watch(activeExerciseIndexProvider).clamp(0, exercises.length - 1);
          final currentExercise = exercises[activeExIndex];

          final logs = ref.watch(activeSessionLogsStreamProvider(session.clientId)).value ?? [];
          final exerciseLogs = logs
              .where((l) => l.blockClientId == currentExercise.blockClientId)
              .toList();
          final completedSetsCount = exerciseLogs.length;
          final totalSets = currentExercise.sets > 0 ? currentExercise.sets : 3;
          final isExerciseDone = completedSetsCount >= totalSets;

          final allWorkoutDone = exercises.every((ex) {
            final exDone = logs.where((l) => l.blockClientId == ex.blockClientId).length;
            final exTotal = ex.sets > 0 ? ex.sets : 3;
            return exDone >= exTotal;
          });

          if (isExerciseDone) {
            // Find next uncompleted exercise
            int nextUnfinishedIndex = -1;
            for (var i = 0; i < exercises.length; i++) {
              final exDone = logs.where((l) => l.blockClientId == exercises[i].blockClientId).length;
              final exTotal = exercises[i].sets > 0 ? exercises[i].sets : 3;
              if (exDone < exTotal) {
                nextUnfinishedIndex = i;
                break;
              }
            }

            return ExerciseCompletedPad(
              exerciseName: currentExercise.name,
              completedSets: completedSetsCount,
              totalSets: totalSets,
              isAllWorkoutDone: allWorkoutDone,
              nextExerciseName: nextUnfinishedIndex != -1 ? exercises[nextUnfinishedIndex].name : null,
              onNextExercise: nextUnfinishedIndex != -1
                  ? () {
                      ref.read(activeExerciseIndexProvider.notifier).state = nextUnfinishedIndex;
                    }
                  : null,
              onFinishWorkout: () {
                showDialog(
                  context: context,
                  builder: (ctx) => WorkoutSummaryDialog(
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
              },
            );
          }

          final suggestion = ref.watch(
            progressionSuggestionProvider((
              blockClientId: currentExercise.blockClientId,
              sectionId: session.sectionId,
              sectionTitle: session.sectionTitle,
              logCount: logs.length,
              fallbackLoad: currentExercise.targetLoad,
              fallbackLoadB: currentExercise.targetLoadB,
              fallbackReps: currentExercise.targetRepCount,
              fallbackRepsB: currentExercise.isSuperset ? currentExercise.targetRepCountB : null,
              loadIncrement: currentExercise.progressionIncrement,
              progressionType: currentExercise.progressionType,
              minReps: currentExercise.progressionMinReps,
              maxReps: currentExercise.progressionMaxReps,
              isGraphResolved: currentExercise.isGraphResolved,
              atEquipmentCap: currentExercise.atEquipmentCap,
              formattedLoad: currentExercise.isSuperset ? currentExercise.formattedTargetLoad : null,
            )),
          ).value ??
              ProgressionSuggestion(
                load: currentExercise.targetLoad,
                loadB: currentExercise.targetLoadB,
                reps: currentExercise.targetRepCount,
                repsB: currentExercise.isSuperset ? currentExercise.targetRepCountB : null,
              );

          Future<void> handleLoggedSet({
            required String prescribedReps,
            required String prescribedLoad,
            required String actualReps,
            required String actualLoad,
            double? rpe,
          }) async {
            final repo = ref.read(workoutRepositoryProvider);
            final currentLogs =
                ref.read(activeSessionLogsStreamProvider(session.clientId)).value ?? [];
            final nextIndex = currentLogs.length + 1;
            final logUniqueId = 'log-${DateTime.now().millisecondsSinceEpoch}';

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
              actualRpe: rpe?.toString() ?? '',
              completed: true,
              createdAt: DateTime.now().toUtc(),
            );

            if (currentExercise.restSeconds > 0) {
              ref.read(restTimerProvider.notifier).start(seconds: currentExercise.restSeconds);
            }

            final newDoneSets = completedSetsCount + 1;
            if (newDoneSets >= totalSets) {
              int nextTargetIndex = -1;
              for (var i = activeExIndex + 1; i < exercises.length; i++) {
                final exDone =
                    currentLogs.where((l) => l.blockClientId == exercises[i].blockClientId).length;
                final exTotal = exercises[i].sets > 0 ? exercises[i].sets : 3;
                if (exDone < exTotal) {
                  nextTargetIndex = i;
                  break;
                }
              }
              if (nextTargetIndex == -1) {
                for (var i = 0; i < activeExIndex; i++) {
                  final exDone =
                      currentLogs.where((l) => l.blockClientId == exercises[i].blockClientId).length;
                  final exTotal = exercises[i].sets > 0 ? exercises[i].sets : 3;
                  if (exDone < exTotal) {
                    nextTargetIndex = i;
                    break;
                  }
                }
              }
              if (nextTargetIndex != -1) {
                ref.read(activeExerciseIndexProvider.notifier).state = nextTargetIndex;
              }
            }
          }

          String fmtLoadNum(double v) =>
              v % 1 == 0 ? v.toInt().toString() : v.toStringAsFixed(1);

          return ThumbZonePad(
            key: ValueKey(
              'pad_${session.clientId}_${currentExercise.blockClientId}_${logs.length}_${suggestion.load}_${suggestion.loadB}',
            ),
            showHeader: false,
            isTimed: currentExercise.isTimed,
            initialDurationSeconds: currentExercise.durationSeconds ?? 60,
            isSuperset: currentExercise.isSuperset,
            exerciseAName: currentExercise.exerciseAName,
            exerciseBName: currentExercise.exerciseBName,
            initialLoad: suggestion.load,
            initialLoadB: suggestion.loadB ?? currentExercise.targetLoadB,
            initialReps: suggestion.reps,
            initialRepsB: suggestion.repsB ??
                (currentExercise.isSuperset ? currentExercise.targetRepCountB : null),
            progressionNote: suggestion.isProgressed
                ? suggestion.reasoning
                : (currentExercise.atEquipmentCap ? 'Equipment cap reached' : null),
            exerciseName: currentExercise.name,
            onLogTimed: (durationSec) => handleLoggedSet(
              prescribedReps: '${currentExercise.durationSeconds ?? 60}s',
              prescribedLoad: '0',
              actualReps: '${durationSec}s',
              actualLoad: '0',
              rpe: null,
            ),
            onLogSuperset: (loadA, loadB, repsA, repsB, rpe) => handleLoggedSet(
              prescribedReps: currentExercise.reps,
              prescribedLoad: suggestion.displayText ?? currentExercise.formattedTargetLoad,
              actualReps: '$repsA / $repsB',
              actualLoad: '${fmtLoadNum(loadA)} / ${fmtLoadNum(loadB)} kg',
              rpe: rpe,
            ),
            onLogSet: (load, reps, rpe) => handleLoggedSet(
              prescribedReps: reps.toString(),
              prescribedLoad: load.toString(),
              actualReps: reps.toString(),
              actualLoad: load.toString(),
              rpe: rpe,
            ),
          );
        },
        orElse: () => null,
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
      final exLogs = logs.where((l) => l.blockClientId == ex.blockClientId && l.completed).toList();
      if (exLogs.isEmpty) return ex;
      final maxLoad = exLogs.map((l) => double.tryParse(l.actualLoad) ?? 0.0).reduce((a, b) => a > b ? a : b);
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

class _ActiveSessionContent extends ConsumerWidget {
  final WorkoutSessionData session;
  final List<RoutineExercise> exercises;
  final int activeExerciseIndex;

  const _ActiveSessionContent({
    required this.session,
    required this.exercises,
    required this.activeExerciseIndex,
  });

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final logsAsync = ref.watch(activeSessionLogsStreamProvider(session.clientId));
    final logs = logsAsync.value ?? [];
    final currentExercise = exercises[activeExerciseIndex];

    // Filter sets logged specifically for the active exercise block
    final exerciseLogs = logs
        .where((l) => l.blockClientId == currentExercise.blockClientId)
        .toList();
    final completedSetsCount = exerciseLogs.length;
    final totalSets = currentExercise.sets > 0 ? currentExercise.sets : 3;
    final currentSetNumber = (completedSetsCount + 1).clamp(1, totalSets);

    final suggestion = ref.watch(
      progressionSuggestionProvider((
        blockClientId: currentExercise.blockClientId,
        sectionId: session.sectionId,
        sectionTitle: session.sectionTitle,
        logCount: completedSetsCount,
        fallbackLoad: currentExercise.targetLoad,
        fallbackLoadB: currentExercise.targetLoadB,
        fallbackReps: currentExercise.targetRepCount,
        fallbackRepsB: currentExercise.isSuperset ? currentExercise.targetRepCountB : null,
        loadIncrement: currentExercise.progressionIncrement,
        progressionType: currentExercise.progressionType,
        minReps: currentExercise.progressionMinReps,
        maxReps: currentExercise.progressionMaxReps,
        isGraphResolved: currentExercise.isGraphResolved,
        atEquipmentCap: currentExercise.atEquipmentCap,
        formattedLoad: currentExercise.isSuperset ? currentExercise.formattedTargetLoad : null,
      )),
    ).value;

    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const SizedBox(height: 4),
          // 1. ACTIVE SESSION TOP BAR
          Row(
            children: [
              Text(
                'ACTIVE SESSION',
                style: AppTypography.labelSmall.copyWith(
                  color: AppColors.primary,
                  letterSpacing: 0.5,
                  fontWeight: FontWeight.bold,
                  fontSize: 10,
                ),
              ),
              const SizedBox(width: 4),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 1),
                decoration: BoxDecoration(
                  color: const Color(0x2298BB6C),
                  borderRadius: BorderRadius.circular(4),
                  border: Border.all(color: AppColors.success.withValues(alpha: 0.3)),
                ),
                child: Text(
                  'LIVE',
                  style: AppTypography.labelSmall.copyWith(
                    color: AppColors.success,
                    fontSize: 8,
                    fontWeight: FontWeight.bold,
                  ),
                ),
              ),
              const SizedBox(width: 6),
              Expanded(
                child: Text(
                  session.sectionTitle,
                  style: AppTypography.titleMedium.copyWith(
                    fontSize: 13,
                    fontWeight: FontWeight.bold,
                  ),
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              const SizedBox(width: 4),
              IconButton(
                tooltip: 'Abandon Workout',
                icon: const Icon(Icons.close_rounded, size: 16, color: AppColors.error),
                style: IconButton.styleFrom(
                  padding: EdgeInsets.zero,
                  minimumSize: const Size(26, 26),
                  tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                  visualDensity: VisualDensity.compact,
                ),
                onPressed: () {
                  showDialog(
                    context: context,
                    builder: (ctx) => AbandonWorkoutDialog(
                      sessionTitle: session.sectionTitle,
                      onConfirmAbandon: () async {
                        await ref
                            .read(workoutRepositoryProvider)
                            .abandonSession(session.clientId);
                        ref.read(restTimerProvider.notifier).stop();
                        ref.read(activeExerciseIndexProvider.notifier).state = 0;
                      },
                    ),
                  );
                },
              ),
              const SizedBox(width: 4),
              OutlinedButton.icon(
                onPressed: () {
                  showDialog(
                    context: context,
                    builder: (ctx) => WorkoutSummaryDialog(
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
                },
                icon: const Icon(Icons.done_all, size: 14),
                label: const Text('Finish', style: TextStyle(fontSize: 12, fontWeight: FontWeight.bold)),
                style: OutlinedButton.styleFrom(
                  foregroundColor: AppColors.onBackground,
                  side: const BorderSide(color: AppColors.outlineVariant),
                  padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                  minimumSize: Size.zero,
                  tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
                ),
              ),
            ],
          ),

          // 2. EXERCISE SWITCHER CHIPS + ADD EXERCISE ACTION
          const SizedBox(height: 4),
          SizedBox(
            height: 34,
            child: ListView.separated(
              scrollDirection: Axis.horizontal,
              itemCount: exercises.length + 1,
              separatorBuilder: (_, _) => const SizedBox(width: 6),
              itemBuilder: (context, index) {
                if (index == exercises.length) {
                  return ActionChip(
                    avatar: const Icon(Icons.add, size: 14, color: AppColors.primary),
                    label: const Text('Add'),
                    backgroundColor: AppColors.surfaceContainer,
                    side: BorderSide(color: AppColors.primary.withValues(alpha: 0.4)),
                    labelStyle: const TextStyle(
                      color: AppColors.primary,
                      fontWeight: FontWeight.bold,
                      fontSize: 12,
                    ),
                    onPressed: () {
                      InWorkoutEditSheet.showAdd(
                        context: context,
                        onSave: (newEx) {
                          ref.read(activeSessionExercisesProvider.notifier).addExercise(newEx);
                          ref.read(activeExerciseIndexProvider.notifier).state = exercises.length;
                        },
                      );
                    },
                  );
                }
                final ex = exercises[index];
                final isSelected = index == activeExerciseIndex;
                final exSetsDone = logs.where((l) => l.blockClientId == ex.blockClientId).length;
                final isAllDone = exSetsDone >= ex.sets && ex.sets > 0;

                return ChoiceChip(
                  avatar: isAllDone
                      ? const Icon(Icons.check_circle_rounded, size: 13, color: AppColors.success)
                      : null,
                  label: Text(ex.name),
                  selected: isSelected,
                  onSelected: (_) {
                    ref.read(activeExerciseIndexProvider.notifier).state = index;
                  },
                  selectedColor: AppColors.primaryContainer,
                  backgroundColor: AppColors.surfaceContainer,
                  visualDensity: VisualDensity.compact,
                  labelStyle: TextStyle(
                    color: isSelected ? AppColors.onBackground : AppColors.onSurfaceVariant,
                    fontWeight: isSelected ? FontWeight.bold : FontWeight.w500,
                    fontSize: 12,
                  ),
                );
              },
            ),
          ),

          const SizedBox(height: 4),

          // 3. MODERN HERO ACTIVE EXERCISE HUD CARD
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
            decoration: BoxDecoration(
              color: AppColors.surfaceContainer,
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: AppColors.outlineVariant.withValues(alpha: 0.6)),
              boxShadow: const [
                BoxShadow(
                  color: Colors.black26,
                  blurRadius: 4,
                  offset: Offset(0, 1),
                ),
              ],
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                // Exercise Name & Swap & Rest Timer Pill
                Row(
                  children: [
                    Expanded(
                      child: Row(
                        children: [
                          Flexible(
                            child: Text(
                              currentExercise.name,
                              style: AppTypography.titleMedium.copyWith(
                                fontSize: 15,
                                fontWeight: FontWeight.bold,
                                color: AppColors.onBackground,
                              ),
                              overflow: TextOverflow.ellipsis,
                            ),
                          ),
                          if (currentExercise.progressionType != null) ...[
                            const SizedBox(width: 6),
                            Container(
                              padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1.5),
                              decoration: BoxDecoration(
                                color: AppColors.primary.withValues(alpha: 0.15),
                                borderRadius: BorderRadius.circular(4),
                              ),
                              child: Text(
                                currentExercise.progressionType == 'double'
                                    ? '${currentExercise.progressionMinReps ?? currentExercise.targetRepCount}-${currentExercise.progressionMaxReps ?? currentExercise.targetRepCount} reps'
                                    : '+${currentExercise.progressionIncrement ?? 2.5}kg',
                                style: AppTypography.labelSmall.copyWith(
                                  fontSize: 10,
                                  fontWeight: FontWeight.bold,
                                  color: AppColors.primary,
                                ),
                              ),
                            ),
                          ],
                        ],
                      ),
                    ),
                    IconButton(
                      key: const Key('hud_demo_btn'),
                      icon: const Icon(Icons.menu_book_outlined, size: 19, color: AppColors.tertiary),
                      tooltip: 'Exercise Demo & Form Cues',
                      style: IconButton.styleFrom(
                        padding: EdgeInsets.zero,
                        minimumSize: const Size(28, 28),
                        tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                      ),
                      onPressed: () => ExerciseDemoSheet.showForExercise(context, currentExercise),
                    ),
                    IconButton(
                      icon: const Icon(Icons.swap_horiz_rounded, size: 20, color: AppColors.primary),
                      tooltip: 'Swap Exercise (e.g. machine busy)',
                      style: IconButton.styleFrom(
                        padding: EdgeInsets.zero,
                        minimumSize: const Size(28, 28),
                        tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                      ),
                      onPressed: () {
                        InWorkoutEditSheet.showSwap(
                          context: context,
                          currentExercise: currentExercise,
                          onSave: (updated) {
                            ref.read(activeSessionExercisesProvider.notifier).swapExercise(activeExerciseIndex, updated);
                          },
                          onRemove: exercises.length > 1
                              ? () {
                                  ref.read(activeSessionExercisesProvider.notifier).removeExercise(activeExerciseIndex);
                                  if (activeExerciseIndex >= exercises.length - 1) {
                                    ref.read(activeExerciseIndexProvider.notifier).state =
                                        (exercises.length - 2).clamp(0, 999);
                                  }
                                }
                              : null,
                        );
                      },
                    ),
                    const SizedBox(width: 4),
                    Text(
                      '${currentExercise.restSeconds}s rest',
                      style: AppTypography.labelSmall.copyWith(
                        color: AppColors.tertiary,
                        fontSize: 11,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 4),

                // Compact 3-Column Display Metrics
                FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.centerLeft,
                  child: Row(
                    children: [
                      Text(
                        completedSetsCount >= totalSets ? 'SETS ' : 'SET ',
                        style: AppTypography.labelSmall.copyWith(
                          color: completedSetsCount >= totalSets ? AppColors.success : AppColors.onSurfaceVariant,
                          fontSize: 10,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      Text(
                        completedSetsCount >= totalSets ? '$totalSets' : '$currentSetNumber',
                        style: AppTypography.titleMedium.copyWith(
                          fontSize: 16,
                          color: completedSetsCount >= totalSets ? AppColors.success : AppColors.primary,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      Text(
                        completedSetsCount >= totalSets ? '/$totalSets ✓' : '/$totalSets',
                        style: AppTypography.labelSmall.copyWith(
                          fontSize: 11,
                          color: completedSetsCount >= totalSets ? AppColors.success : AppColors.onSurfaceVariant,
                          fontWeight: completedSetsCount >= totalSets ? FontWeight.bold : FontWeight.normal,
                        ),
                      ),
                      const SizedBox(width: 24),
                      if (currentExercise.isTimed) ...[
                        Text(
                          'DURATION ',
                          style: AppTypography.labelSmall.copyWith(
                            color: AppColors.onSurfaceVariant,
                            fontSize: 10,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        Text(
                          '${currentExercise.formattedTargetDuration} (${currentExercise.durationSeconds ?? 60}s)',
                          style: AppTypography.titleMedium.copyWith(
                            fontSize: 15,
                            color: AppColors.onBackground,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                      ] else ...[
                        Text(
                          'TARGET ',
                          style: AppTypography.labelSmall.copyWith(
                            color: AppColors.onSurfaceVariant,
                            fontSize: 10,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        Text(
                          currentExercise.isSuperset
                              ? currentExercise.reps
                              : (currentExercise.progressionType == 'double'
                                  ? '${suggestion?.reps ?? currentExercise.targetRepCount} reps (${currentExercise.reps})'
                                  : '${suggestion?.reps ?? currentExercise.reps} reps'),
                          style: AppTypography.titleMedium.copyWith(
                            fontSize: 15,
                            color: AppColors.onBackground,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        const SizedBox(width: 24),
                        Text(
                          'LOAD ',
                          style: AppTypography.labelSmall.copyWith(
                            color: AppColors.onSurfaceVariant,
                            fontSize: 10,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        Text(
                          currentExercise.isSuperset
                              ? (suggestion?.formattedLoad ?? currentExercise.formattedTargetLoad)
                              : '${(suggestion?.load ?? currentExercise.targetLoad).toStringAsFixed((suggestion?.load ?? currentExercise.targetLoad) % 1 == 0 ? 0 : 1)} kg',
                          style: AppTypography.titleMedium.copyWith(
                            fontSize: 15,
                            color: AppColors.onBackground,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
                const SizedBox(height: 4),

                // Set Completion Progress Pills
                Row(
                  children: List.generate(totalSets, (index) {
                    final isDone = index < completedSetsCount;
                    final isCurrent = index == completedSetsCount;
                    return Expanded(
                      child: Container(
                        height: 4,
                        margin: EdgeInsets.only(right: index < totalSets - 1 ? 4 : 0),
                        decoration: BoxDecoration(
                          color: isDone
                              ? AppColors.primary
                              : (isCurrent
                                  ? AppColors.primary.withValues(alpha: 0.45)
                                  : AppColors.surfaceContainerHighest),
                          borderRadius: BorderRadius.circular(2),
                        ),
                      ),
                    );
                  }),
                ),

                // Autoregulation / Progression tracker note (if present)
                if (suggestion != null && suggestion.reasoning != null && suggestion.reasoning!.isNotEmpty) ...[
                  const SizedBox(height: 4),
                  Row(
                    children: [
                      const Icon(Icons.trending_up, size: 11, color: AppColors.primary),
                      const SizedBox(width: 4),
                      Expanded(
                        child: Text(
                          suggestion.reasoning!,
                          style: AppTypography.labelSmall.copyWith(
                            color: AppColors.primary,
                            fontSize: 9,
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
          ),

          const SizedBox(height: 6),

          // 4. COMPLETED SETS SECTION
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text(
                'COMPLETED SETS',
                style: AppTypography.labelSmall.copyWith(
                  letterSpacing: 1.1,
                  fontWeight: FontWeight.bold,
                ),
              ),
              if (logs.isNotEmpty)
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
                  decoration: BoxDecoration(
                    color: AppColors.surfaceContainerHigh,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Text(
                    '${logs.length}',
                    style: AppTypography.labelSmall.copyWith(
                      color: AppColors.primary,
                      fontSize: 10,
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                ),
            ],
          ),
          const SizedBox(height: 4),

          Expanded(
            child: logsAsync.when(
              data: (logsList) {
                if (logsList.isEmpty) {
                  return const SingleChildScrollView(
                    child: Padding(
                      padding: EdgeInsets.symmetric(vertical: 8),
                      child: Center(
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Icon(
                              Icons.fitness_center_rounded,
                              size: 28,
                              color: Color(0x66DBC0C4),
                            ),
                            SizedBox(height: 4),
                            Text(
                              'No completed sets yet.',
                              style: AppTypography.bodyMedium,
                            ),
                            SizedBox(height: 2),
                            Text(
                              'Adjust weight below and tap Log Set!',
                              style: AppTypography.labelSmall,
                            ),
                          ],
                        ),
                      ),
                    ),
                  );
                }

                return ListView.builder(
                  itemCount: logsList.length,
                  itemBuilder: (context, index) {
                    final log = logsList[index];
                    return SetLogCard(log: log);
                  },
                );
              },
              loading: () => const Center(child: CircularProgressIndicator()),
              error: (err, _) => Center(child: Text('Error: $err')),
            ),
          ),
        ],
      ),
    );
  }
}

class _CloudSyncBadge extends StatelessWidget {
  final ServerConnectionState health;
  final int pendingCount;
  final bool isSyncing;

  const _CloudSyncBadge({
    required this.health,
    required this.pendingCount,
    this.isSyncing = false,
  });

  @override
  Widget build(BuildContext context) {
    final (Color bg, Color border, Color text, IconData icon, String label) = () {
      if (isSyncing) {
        return (
          const Color(0x227AA89F),
          AppColors.secondary,
          AppColors.secondary,
          Icons.sync_rounded,
          'Syncing with PC...',
        );
      }
      if (health.state == ConnectionStateEnum.checking) {
        return (
          const Color(0x227AA89F),
          AppColors.secondary,
          AppColors.secondary,
          Icons.sync_rounded,
          'Connecting...',
        );
      }
      if (health.state == ConnectionStateEnum.offline) {
        if (pendingCount > 0) {
          return (
            const Color(0x22E6C384),
            const Color(0xFFE6C384),
            const Color(0xFFE6C384),
            Icons.offline_bolt_rounded,
            '$pendingCount pending',
          );
        }
        return (
          const Color(0x22727169),
          AppColors.outline,
          AppColors.onSurfaceVariant,
          Icons.cloud_off_rounded,
          'Offline',
        );
      }
      // Online
      if (pendingCount == 0) {
        return (
          const Color(0x2298BB6C),
          AppColors.success,
          AppColors.success,
          Icons.cloud_done_rounded,
          'Synced',
        );
      }
      return (
        const Color(0x22E6C384),
        const Color(0xFFE6C384),
        const Color(0xFFE6C384),
        Icons.cloud_upload_rounded,
        '$pendingCount pending',
      );
    }();

    return Container(
      margin: const EdgeInsets.symmetric(vertical: 11),
      padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 3),
      decoration: BoxDecoration(
        color: bg,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: border),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 13, color: text),
          const SizedBox(width: 4),
          Text(
            label,
            style: AppTypography.labelSmall.copyWith(
              color: text,
              fontWeight: FontWeight.bold,
              fontSize: 10,
            ),
          ),
        ],
      ),
    );
  }
}
