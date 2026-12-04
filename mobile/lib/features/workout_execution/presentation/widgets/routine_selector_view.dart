import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/database/app_database.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../controller/workout_execution_controller.dart';
import '../../domain/routine_cycle_info.dart';
import '../../domain/routine_model.dart';
import 'exercise_demo_sheet.dart';

/// Clean "Today's Workout" home dashboard inspired by Modern Strong/Hevy UX.
class RoutineSelectorView extends ConsumerWidget {
  final Future<void> Function({
    required int workflowId,
    required String sectionId,
    required String sectionTitle,
  }) onStartWorkout;

  const RoutineSelectorView({
    super.key,
    required this.onStartWorkout,
  });

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final routinesAsync = ref.watch(parsedRoutinesStreamProvider);

    return routinesAsync.when(
      loading: () => const Center(child: CircularProgressIndicator()),
      error: (err, _) => Center(child: Text('Error: $err')),
      data: (routines) {
        if (routines.isEmpty) {
          return const Center(child: Text('No routines available.'));
        }

        final selectedRoutineId =
            ref.watch(selectedRoutineIdProvider) ?? routines.first.id;
        final selectedRoutine = routines.firstWhere(
          (r) => r.id == selectedRoutineId,
          orElse: () => routines.first,
        );

        final sections = selectedRoutine.sections;
        final completedSessions =
            ref.watch(completedSessionsStreamProvider).value ?? [];
        final cycleInfo = RoutineCycleInfo.calculate(
          sections: sections,
          completedSessions: completedSessions,
          workflowId: selectedRoutine.id,
          graphCurrentDayId: selectedRoutine.graphState?.currentDayId,
        );

        final selectedSectionId = ref.watch(selectedSectionIdProvider) ??
            cycleInfo.nextSection?.id ??
            (sections.isNotEmpty ? sections.first.id : null);
        final selectedSection = sections.firstWhere(
          (s) => s.id == selectedSectionId,
          orElse: () => sections.isNotEmpty
              ? sections.first
              : const RoutineSection(id: 'sec_1', title: 'Default Workout'),
        );

        final isNextInCycle =
            cycleInfo.nextSection?.id == selectedSection.id;

        return SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(20, 8, 20, 28),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Compact routine switcher when more than 1 routine exists
              if (routines.length > 1) ...[
                SizedBox(
                  height: 36,
                  child: ListView.separated(
                    scrollDirection: Axis.horizontal,
                    itemCount: routines.length,
                    separatorBuilder: (_, _) => const SizedBox(width: 8),
                    itemBuilder: (context, index) {
                      final r = routines[index];
                      final isSelected = r.id == selectedRoutine.id;
                      return ChoiceChip(
                        label: Text(r.name),
                        selected: isSelected,
                        onSelected: (_) {
                          ref.read(selectedRoutineIdProvider.notifier).state =
                              r.id;
                          ref.read(selectedSectionIdProvider.notifier).state =
                              null;
                        },
                        visualDensity: VisualDensity.compact,
                        selectedColor:
                            AppColors.primary.withValues(alpha: 0.2),
                        backgroundColor: AppColors.surfaceContainerLow,
                        side: BorderSide(
                          color: isSelected
                              ? AppColors.primary.withValues(alpha: 0.6)
                              : AppColors.surfaceContainerHighest,
                        ),
                        labelStyle: TextStyle(
                          fontSize: 12,
                          color: isSelected
                              ? AppColors.primary
                              : AppColors.onSurfaceVariant,
                          fontWeight:
                              isSelected ? FontWeight.w700 : FontWeight.w500,
                        ),
                      );
                    },
                  ),
                ),
                const SizedBox(height: 16),
              ],

              // Section label
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text(
                    "TODAY'S WORKOUT",
                    style: AppTypography.labelSmall.copyWith(
                      color: AppColors.secondary.withValues(alpha: 0.85),
                      letterSpacing: 1.4,
                      fontWeight: FontWeight.w700,
                      fontSize: 11,
                    ),
                  ),
                  if (selectedRoutine.graphState != null)
                    Text(
                      'Cycle ${selectedRoutine.graphState!.cycleCount} · Week ${selectedRoutine.graphState!.weekCount}',
                      style: AppTypography.labelSmall.copyWith(
                        color: AppColors.onSurfaceVariant,
                        fontSize: 11,
                      ),
                    ),
                ],
              ),
              const SizedBox(height: 10),

              // Featured Hero Card
              _TodayHeroCard(
                section: selectedSection,
                isNextInCycle: isNextInCycle,
                onPreview: () => _showDayPreviewSheet(
                  context: context,
                  section: selectedSection,
                  onStart: () => onStartWorkout(
                    workflowId: selectedRoutine.id,
                    sectionId: selectedSection.id,
                    sectionTitle: selectedSection.title,
                  ),
                ),
                onStart: () => onStartWorkout(
                  workflowId: selectedRoutine.id,
                  sectionId: selectedSection.id,
                  sectionTitle: selectedSection.title,
                ),
              ),

              const SizedBox(height: 24),

              // All Days header
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text(
                    'ALL DAYS',
                    style: AppTypography.labelSmall.copyWith(
                      color: AppColors.secondary.withValues(alpha: 0.85),
                      letterSpacing: 1.4,
                      fontWeight: FontWeight.w700,
                      fontSize: 11,
                    ),
                  ),
                  Text(
                    '${sections.length} ${sections.length == 1 ? 'day' : 'days'}',
                    style: AppTypography.bodyMedium.copyWith(
                      color: AppColors.outline,
                      fontSize: 12,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 10),

              // Clean vertical list of all days
              ...sections.map((section) {
                final isSelected = section.id == selectedSection.id;
                final isNext = section.id == cycleInfo.nextSection?.id;
                final lastDone = _findLastSessionForSection(
                  section: section,
                  workflowId: selectedRoutine.id,
                  completedSessions: completedSessions,
                );

                return Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: _DayListCard(
                    section: section,
                    isSelected: isSelected,
                    isNextInCycle: isNext,
                    lastSession: lastDone,
                    onTap: () {
                      ref.read(selectedSectionIdProvider.notifier).state =
                          section.id;
                    },
                    onOpenPreview: () {
                      ref.read(selectedSectionIdProvider.notifier).state =
                          section.id;
                      _showDayPreviewSheet(
                        context: context,
                        section: section,
                        onStart: () => onStartWorkout(
                          workflowId: selectedRoutine.id,
                          sectionId: section.id,
                          sectionTitle: section.title,
                        ),
                      );
                    },
                  ),
                );
              }),
            ],
          ),
        );
      },
    );
  }

  WorkoutSessionData? _findLastSessionForSection({
    required RoutineSection section,
    required int workflowId,
    required List<WorkoutSessionData> completedSessions,
  }) {
    final normalizedTitle = section.title.trim().toLowerCase();
    for (final s in completedSessions) {
      if (s.workflowId != workflowId) continue;
      if (s.sectionId == section.id ||
          s.sectionTitle.trim().toLowerCase() == normalizedTitle) {
        return s;
      }
    }
    return null;
  }

  void _showDayPreviewSheet({
    required BuildContext context,
    required RoutineSection section,
    required Future<void> Function() onStart,
  }) {
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      backgroundColor: AppColors.surfaceContainer,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
      ),
      builder: (ctx) {
        return SafeArea(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(20, 14, 20, 20),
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
                        section.title,
                        style: AppTypography.titleLarge.copyWith(fontSize: 19),
                      ),
                    ),
                    Text(
                      '${section.exercises.length} exercises',
                      style: AppTypography.labelSmall.copyWith(
                        color: AppColors.primary,
                      ),
                    ),
                  ],
                ),
                if (section.subtitle.isNotEmpty) ...[
                  const SizedBox(height: 4),
                  Text(
                    section.subtitle,
                    style: AppTypography.bodyMedium.copyWith(
                      color: AppColors.onSurfaceVariant,
                      fontSize: 13,
                    ),
                  ),
                ],
                const SizedBox(height: 14),
                Flexible(
                  child: ListView.separated(
                    shrinkWrap: true,
                    itemCount: section.exercises.length,
                    separatorBuilder: (_, _) => const SizedBox(height: 8),
                    itemBuilder: (_, index) {
                      final ex = section.exercises[index];
                      return Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 12,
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
                          children: [
                            Container(
                              width: 26,
                              height: 26,
                              decoration: BoxDecoration(
                                color: AppColors.surfaceContainerHigh,
                                borderRadius: BorderRadius.circular(7),
                              ),
                              child: Center(
                                child: Text(
                                  '${index + 1}',
                                  style: AppTypography.labelSmall.copyWith(
                                    fontWeight: FontWeight.w700,
                                    color: AppColors.onSurface,
                                  ),
                                ),
                              ),
                            ),
                            const SizedBox(width: 12),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    ex.name,
                                    style: AppTypography.labelLarge
                                        .copyWith(fontSize: 14),
                                  ),
                                  const SizedBox(height: 2),
                                  Text(
                                    ex.isTimed
                                        ? '${ex.sets} × ${ex.formattedTargetDuration} · ${ex.restSeconds}s rest'
                                        : '${ex.sets} sets × ${ex.reps} reps · ${ex.formattedTargetLoad}',
                                    style: AppTypography.labelSmall.copyWith(
                                      color: AppColors.outline,
                                      fontSize: 12,
                                    ),
                                  ),
                                ],
                              ),
                            ),
                            IconButton(
                              icon: const Icon(
                                Icons.menu_book_outlined,
                                size: 18,
                                color: AppColors.tertiary,
                              ),
                              tooltip: 'Exercise Demo',
                              onPressed: () =>
                                  ExerciseDemoSheet.showForExercise(ctx, ex),
                            ),
                          ],
                        ),
                      );
                    },
                  ),
                ),
                const SizedBox(height: 16),
                SizedBox(
                  width: double.infinity,
                  height: 50,
                  child: FilledButton.icon(
                    onPressed: () {
                      Navigator.of(ctx).pop();
                      onStart();
                    },
                    icon: const Icon(Icons.play_arrow_rounded, size: 22),
                    label: const Text(
                      'Start Workout',
                      style: TextStyle(
                        fontSize: 15,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    style: FilledButton.styleFrom(
                      backgroundColor: AppColors.primary,
                      foregroundColor: AppColors.onPrimary,
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(14),
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _TodayHeroCard extends StatelessWidget {
  final RoutineSection section;
  final bool isNextInCycle;
  final VoidCallback onPreview;
  final VoidCallback onStart;

  const _TodayHeroCard({
    required this.section,
    required this.isNextInCycle,
    required this.onPreview,
    required this.onStart,
  });

  String _buildPreviewSummary() {
    if (section.exercises.isEmpty) return 'No exercises configured';
    final names = section.exercises.take(3).map((e) {
      final firstPart = e.name.split('(').first.trim();
      return firstPart.split('+').first.trim();
    }).join(' · ');
    final countLabel =
        '${section.exercises.length} ${section.exercises.length == 1 ? 'exercise' : 'exercises'}';
    return '$names · $countLabel';
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(20),
        border: Border.all(
          color: AppColors.primary.withValues(alpha: 0.45),
          width: 1.2,
        ),
        boxShadow: [
          BoxShadow(
            color: AppColors.primary.withValues(alpha: 0.12),
            blurRadius: 22,
            offset: const Offset(0, 4),
          ),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Flexible(
                child: Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                  decoration: BoxDecoration(
                    color: AppColors.primary,
                    borderRadius: BorderRadius.circular(999),
                  ),
                  child: Text(
                    isNextInCycle ? 'NEXT IN CYCLE' : 'SELECTED DAY',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontSize: 10,
                      fontWeight: FontWeight.w800,
                      color: AppColors.onPrimary,
                      letterSpacing: 0.6,
                    ),
                  ),
                ),
              ),
              const SizedBox(width: 8),
              InkWell(
                key: const Key('hero_preview_exercises_btn'),
                onTap: onPreview,
                borderRadius: BorderRadius.circular(8),
                child: Padding(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 6, vertical: 3),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      const Icon(
                        Icons.format_list_bulleted_rounded,
                        size: 14,
                        color: AppColors.onSurfaceVariant,
                      ),
                      const SizedBox(width: 4),
                      Text(
                        'Exercises',
                        style: AppTypography.labelSmall.copyWith(
                          color: AppColors.onSurfaceVariant,
                          fontSize: 11,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 12),
          Text(
            section.title,
            style: AppTypography.displayLarge.copyWith(
              fontSize: 22,
              height: 1.18,
            ),
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
          ),
          const SizedBox(height: 6),
          Text(
            _buildPreviewSummary(),
            style: AppTypography.bodyMedium.copyWith(
              color: AppColors.outline,
              fontSize: 13,
            ),
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
          ),
          const SizedBox(height: 16),
          SizedBox(
            width: double.infinity,
            height: 50,
            child: ElevatedButton.icon(
              key: const Key('start_workout_cta'),
              onPressed: onStart,
              icon: const Icon(Icons.play_arrow_rounded, size: 22),
              label: const Text(
                'Start Workout',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  fontSize: 15,
                  fontWeight: FontWeight.w800,
                  letterSpacing: 0.2,
                ),
              ),
              style: ElevatedButton.styleFrom(
                backgroundColor: AppColors.primary,
                foregroundColor: AppColors.onPrimary,
                elevation: 0,
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(999),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _DayListCard extends StatelessWidget {
  final RoutineSection section;
  final bool isSelected;
  final bool isNextInCycle;
  final WorkoutSessionData? lastSession;
  final VoidCallback onTap;
  final VoidCallback onOpenPreview;

  const _DayListCard({
    required this.section,
    required this.isSelected,
    required this.isNextInCycle,
    required this.lastSession,
    required this.onTap,
    required this.onOpenPreview,
  });

  String _formatRelativeLastDone() {
    if (lastSession == null) return '';
    final dt = lastSession!.completedAt ?? lastSession!.startedAt;
    final diff = DateTime.now().toUtc().difference(dt.toUtc());
    if (diff.inDays >= 1) return ' · Last done ${diff.inDays}d ago';
    if (diff.inHours >= 1) return ' · Last done ${diff.inHours}h ago';
    return ' · Done today';
  }

  @override
  Widget build(BuildContext context) {
    final exCount =
        '${section.exercises.length} ${section.exercises.length == 1 ? 'exercise' : 'exercises'}';

    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(14),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
        decoration: BoxDecoration(
          color: AppColors.surfaceContainerLow,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(
            color: isSelected
                ? AppColors.primary.withValues(alpha: 0.5)
                : AppColors.surfaceContainerHighest,
            width: isSelected ? 1.2 : 1,
          ),
        ),
        child: Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    section.title,
                    style: AppTypography.titleMedium.copyWith(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                      color: AppColors.onSurface,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  const SizedBox(height: 5),
                  Row(
                    children: [
                      if (isNextInCycle) ...[
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 8,
                            vertical: 2,
                          ),
                          decoration: BoxDecoration(
                            color: AppColors.secondary,
                            borderRadius: BorderRadius.circular(999),
                          ),
                          child: const Text(
                            'Next',
                            style: TextStyle(
                              fontSize: 10,
                              fontWeight: FontWeight.w800,
                              color: AppColors.onSecondary,
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                      ],
                      Flexible(
                        child: Text(
                          '$exCount${_formatRelativeLastDone()}',
                          style: AppTypography.bodyMedium.copyWith(
                            color: AppColors.outline,
                            fontSize: 12,
                          ),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            IconButton(
              icon: const Icon(
                Icons.chevron_right_rounded,
                color: AppColors.outline,
              ),
              tooltip: 'Preview day exercises',
              onPressed: onOpenPreview,
            ),
          ],
        ),
      ),
    );
  }
}
