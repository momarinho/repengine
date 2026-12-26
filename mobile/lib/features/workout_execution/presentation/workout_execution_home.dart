part of 'workout_execution_screen.dart';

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
          return (AppColors.warning, '$pendingCount pending');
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
