part of 'routine_selector_view.dart';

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
