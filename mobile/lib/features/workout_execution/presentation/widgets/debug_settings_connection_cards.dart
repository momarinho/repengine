part of 'debug_settings_drawer.dart';

extension _DiagnosticsConnectionCards on _DiagnosticsSettingsListViewState {
  Widget _buildSyncActionCard(SyncState syncState, ServerConnectionState health) {
    final isSyncing = syncState.status == SyncStatus.syncing;
    final isOnline = health.isOnline;

    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: AppColors.outlineVariant.withValues(alpha: 0.5)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              const Icon(Icons.sync_rounded, color: AppColors.primary, size: 20),
              const SizedBox(width: 8),
              Text('Cloud Synchronization', style: AppTypography.labelMedium),
              const Spacer(),
              if (syncState.lastSyncedAt != null)
                Text(
                  'Last: ${_formatTime(syncState.lastSyncedAt!)}',
                  style: AppTypography.labelSmall.copyWith(color: AppColors.onSurfaceVariant, fontSize: 10),
                ),
            ],
          ),
          const SizedBox(height: 8),
          Text(
            'Pushes offline sets to PC and pulls routines via delta sync.',
            style: AppTypography.labelSmall.copyWith(color: AppColors.onSurfaceVariant),
          ),
          const SizedBox(height: 12),
          SizedBox(
            width: double.infinity,
            child: ElevatedButton.icon(
              onPressed: (!isOnline || isSyncing)
                  ? null
                  : () async {
                      HapticFeedback.lightImpact();
                      final success = await ref
                          .read(syncEngineProvider.notifier)
                          .syncNow(forceFullSync: true);
                      if (success) {
                        ref.read(selectedRoutineIdProvider.notifier).state = null;
                        ref.read(selectedSectionIdProvider.notifier).state = null;
                      }
                      if (mounted) {
                        ScaffoldMessenger.of(context).showSnackBar(
                          SnackBar(
                            content: Text(
                              success
                                  ? 'Sync completed successfully!'
                                  : 'Sync failed. Please check your connection.',
                            ),
                            backgroundColor:
                                success ? AppColors.success : AppColors.primary,
                            duration: const Duration(seconds: 2),
                          ),
                        );
                      }
                    },
              icon: isSyncing
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2, color: AppColors.onPrimary),
                    )
                  : const Icon(Icons.cloud_sync_rounded, size: 18),
              label: Text(
                isSyncing
                    ? 'Syncing with PC...'
                    : (!isOnline ? 'Offline (Cannot Sync)' : 'Sync Now (Push & Pull)'),
              ),
              style: ElevatedButton.styleFrom(
                backgroundColor: AppColors.primary,
                foregroundColor: AppColors.onPrimary,
                disabledBackgroundColor: AppColors.surfaceContainerHigh,
                disabledForegroundColor: AppColors.outline,
                padding: const EdgeInsets.symmetric(vertical: 12),
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
              ),
            ),
          ),
          if (syncState.errorMessage != null) ...[
            const SizedBox(height: 8),
            Container(
              width: double.infinity,
              padding: const EdgeInsets.all(8),
              decoration: BoxDecoration(
                color: AppColors.surfaceContainerLowest,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(color: AppColors.primary.withValues(alpha: 0.3)),
              ),
              child: Text(
                syncState.errorMessage!,
                style: AppTypography.labelSmall.copyWith(color: AppColors.primary, fontSize: 10),
              ),
            ),
          ],
        ],
      ),
    );
  }

  String _formatTime(DateTime dt) {
    final local = dt.toLocal();
    final h = local.hour.toString().padLeft(2, '0');
    final m = local.minute.toString().padLeft(2, '0');
    final s = local.second.toString().padLeft(2, '0');
    return '$h:$m:$s';
  }

  Widget _buildConnectionStatusCard(ServerConnectionState health) {
    final (Color badgeBg, Color badgeColor, IconData icon, String title) = switch (health.state) {
      ConnectionStateEnum.online => (
          AppColors.success.withValues(alpha: 0.14),
          AppColors.success,
          Icons.check_circle_rounded,
          'Docker Active on PC',
        ),
      ConnectionStateEnum.offline => (
          AppColors.primaryContainer.withValues(alpha: 0.14),
          AppColors.primary,
          Icons.wifi_off_rounded,
          'PC Offline / Disconnected',
        ),
      ConnectionStateEnum.checking => (
          AppColors.tertiary.withValues(alpha: 0.14),
          AppColors.secondary,
          Icons.sync_rounded,
          'Checking connection...',
        ),
    };

    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: badgeColor.withValues(alpha: 0.4)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                padding: const EdgeInsets.all(6),
                decoration: BoxDecoration(color: badgeBg, shape: BoxShape.circle),
                child: Icon(icon, color: badgeColor, size: 18),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(title, style: AppTypography.titleMedium.copyWith(color: badgeColor)),
                    if (health.latencyMs != null)
                      Text(
                        'Latency: ${health.latencyMs} ms',
                        style: AppTypography.labelSmall.copyWith(color: AppColors.onSurfaceVariant),
                      ),
                  ],
                ),
              ),
              ElevatedButton.icon(
                onPressed: _isTesting ? null : _testConnection,
                icon: _isTesting
                    ? const SizedBox(
                        width: 14,
                        height: 14,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Icon(Icons.refresh, size: 16),
                label: Text(_isTesting ? 'Ping...' : 'Ping'),
                style: ElevatedButton.styleFrom(
                  minimumSize: Size.zero,
                  backgroundColor: AppColors.surfaceContainerLowest,
                  foregroundColor: AppColors.onSurface,
                  padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
                  textStyle: AppTypography.labelSmall,
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(8),
                    side: const BorderSide(color: AppColors.outlineVariant),
                  ),
                ),
              ),
            ],
          ),
          if (health.errorMessage != null) ...[
            const SizedBox(height: 8),
            Container(
              padding: const EdgeInsets.all(8),
              decoration: BoxDecoration(
                color: AppColors.surfaceContainerLowest,
                borderRadius: BorderRadius.circular(8),
              ),
              child: Text(
                health.errorMessage!,
                style: AppTypography.labelSmall.copyWith(color: AppColors.primaryContainer),
              ),
            ),
          ],
          if (health.state == ConnectionStateEnum.offline) ...[
            const SizedBox(height: 8),
            InkWell(
              borderRadius: BorderRadius.circular(6),
              onTap: _isScanning ? null : _autoDetectHost,
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 4),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    const Icon(Icons.radar_rounded, size: 14, color: AppColors.primary),
                    const SizedBox(width: 4),
                    Text(
                      _isScanning ? 'Scanning local network...' : 'Auto-detect PC on Wi-Fi',
                      style: AppTypography.labelSmall.copyWith(
                        color: AppColors.primary,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildHostConfigCard(String currentHost) {
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: AppColors.outlineVariant.withValues(alpha: 0.5)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('API Endpoint (VPS / LAN)', style: AppTypography.labelMedium),
          const SizedBox(height: 8),
          TextField(
            controller: _hostController,
            style: AppTypography.bodyMedium,
            decoration: InputDecoration(
              isDense: true,
              filled: true,
              fillColor: AppColors.surfaceContainerLowest,
              hintText: 'https://your-domain.com/api or http://192.168.x.x:8080',
              hintStyle: AppTypography.bodyMedium.copyWith(color: AppColors.outline),
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(10),
                borderSide: const BorderSide(color: AppColors.outlineVariant),
              ),
              enabledBorder: OutlineInputBorder(
                borderRadius: BorderRadius.circular(10),
                borderSide: const BorderSide(color: AppColors.outlineVariant),
              ),
              suffixIcon: IconButton(
                icon: const Icon(Icons.save, size: 20, color: AppColors.primary),
                tooltip: 'Save Host',
                onPressed: () async {
                  await ref.read(serverHostProvider.notifier).setHost(_hostController.text);
                  await ref.read(serverHealthProvider.notifier).checkHealth();
                  if (!mounted) return;
                  ScaffoldMessenger.of(context).showSnackBar(
                    const SnackBar(content: Text('Host saved successfully!')),
                  );
                },
              ),
            ),
          ),
          const SizedBox(height: 10),
          SizedBox(
            width: double.infinity,
            height: 44,
            child: ElevatedButton.icon(
              onPressed: _isScanning ? null : _autoDetectHost,
              icon: _isScanning
                  ? const SizedBox(
                      width: 14,
                      height: 14,
                      child: CircularProgressIndicator(strokeWidth: 2, color: AppColors.onPrimary),
                    )
                  : const Icon(Icons.radar_rounded, size: 18),
              label: Text(_isScanning ? 'Scanning local Wi-Fi...' : 'Auto-Detect PC (Wi-Fi)'),
              style: ElevatedButton.styleFrom(
                backgroundColor: AppColors.primaryContainer,
                foregroundColor: AppColors.onBackground,
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
              ),
            ),
          ),
          const SizedBox(height: 12),
          Text('Quick presets:', style: AppTypography.labelSmall.copyWith(color: AppColors.onSurfaceVariant)),
          const SizedBox(height: 6),
          Wrap(
            spacing: 8,
            runSpacing: 6,
            children: [
              _presetChip('Wi-Fi PC (192.168.100.2:8080)', 'http://192.168.100.2:8080'),
              _presetChip('Desktop (localhost:8080)', 'http://localhost:8080'),
              _presetChip('Emulator (10.0.2.2:8080)', 'http://10.0.2.2:8080'),
            ],
          ),
        ],
      ),
    );
  }

  Widget _presetChip(String label, String host) {
    return ActionChip(
      label: Text(label),
      labelStyle: AppTypography.labelSmall.copyWith(color: AppColors.onSurface),
      backgroundColor: AppColors.surfaceContainerHigh,
      side: const BorderSide(color: AppColors.outlineVariant),
      onPressed: () {
        _hostController.text = host;
        ref.read(serverHostProvider.notifier).setHost(host);
        _testConnection();
      },
    );
  }
}
