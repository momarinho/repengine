part of 'debug_settings_drawer.dart';

extension _DiagnosticsAccountCard on _DiagnosticsSettingsListViewState {
  Widget _buildAthleteAccountCard(AuthState authState, ServerConnectionState health) {
    final isAuthenticated = authState.isAuthenticated;
    final isAuthenticating = authState.status == AuthStatus.authenticating;

    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(
          color: isAuthenticated
              ? AppColors.success.withValues(alpha: 0.4)
              : AppColors.outlineVariant.withValues(alpha: 0.5),
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(
                isAuthenticated ? Icons.account_circle : Icons.account_circle_outlined,
                color: isAuthenticated ? AppColors.success : AppColors.secondary,
                size: 20,
              ),
              const SizedBox(width: 8),
              const Text('RepEngine Web Account', style: AppTypography.labelMedium),
              const Spacer(),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                decoration: BoxDecoration(
                  color: isAuthenticated
                      ? AppColors.success.withValues(alpha: 0.14)
                      : AppColors.surfaceContainerHigh,
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(
                    color: isAuthenticated ? AppColors.success : AppColors.outlineVariant,
                    width: 0.8,
                  ),
                ),
                child: Text(
                  isAuthenticated ? 'Connected' : 'Guest / Offline',
                  style: AppTypography.labelSmall.copyWith(
                    color: isAuthenticated ? AppColors.success : AppColors.onSurfaceVariant,
                    fontSize: 10,
                    fontWeight: FontWeight.bold,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 10),
          if (isAuthenticated) ...[
            Text(
              'Active session with access to desktop routines.',
              style: AppTypography.labelSmall.copyWith(color: AppColors.onSurfaceVariant),
            ),
            const SizedBox(height: 12),
            Container(
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: AppColors.surfaceContainerLowest,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(color: AppColors.outlineVariant),
              ),
              child: Row(
                children: [
                  const Icon(Icons.badge_outlined, size: 16, color: AppColors.primary),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      authState.email ?? 'Athlete',
                      style: AppTypography.bodyMedium.copyWith(
                        fontWeight: FontWeight.w600,
                        color: AppColors.onSurface,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  if (authState.userId != null)
                    Text(
                      'ID #${authState.userId}',
                      style: AppTypography.labelSmall.copyWith(
                        color: AppColors.onSurfaceVariant,
                        fontSize: 10,
                      ),
                    ),
                ],
              ),
            ),
            const SizedBox(height: 12),
            SizedBox(
              width: double.infinity,
              height: 48,
              child: OutlinedButton.icon(
                onPressed: () async {
                  HapticFeedback.lightImpact();
                  await ref.read(authStateProvider.notifier).logout();
                  if (mounted) {
                    ScaffoldMessenger.of(context).showSnackBar(
                      const SnackBar(
                        content: Text('Disconnected. App operating in offline mode.'),
                        duration: Duration(seconds: 2),
                      ),
                    );
                  }
                },
                icon: const Icon(Icons.logout, size: 16),
                label: const Text('Disconnect / Switch Account'),
                style: OutlinedButton.styleFrom(
                  foregroundColor: AppColors.onSurfaceVariant,
                  side: const BorderSide(color: AppColors.outlineVariant),
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                ),
              ),
            ),
          ] else ...[
            Text(
              'Sign in with your email and password registered on Desktop to sync your routines.',
              style: AppTypography.labelSmall.copyWith(color: AppColors.onSurfaceVariant),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _emailController,
              keyboardType: TextInputType.emailAddress,
              autocorrect: false,
              style: AppTypography.bodyMedium,
              decoration: InputDecoration(
                isDense: true,
                filled: true,
                fillColor: AppColors.surfaceContainerLowest,
                prefixIcon: const Icon(Icons.email_outlined, size: 18, color: AppColors.onSurfaceVariant),
                hintText: 'athlete@repengine.com',
                hintStyle: AppTypography.bodyMedium.copyWith(color: AppColors.outline),
                border: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(10),
                  borderSide: const BorderSide(color: AppColors.outlineVariant),
                ),
                enabledBorder: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(10),
                  borderSide: const BorderSide(color: AppColors.outlineVariant),
                ),
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _passwordController,
              obscureText: true,
              style: AppTypography.bodyMedium,
              decoration: InputDecoration(
                isDense: true,
                filled: true,
                fillColor: AppColors.surfaceContainerLowest,
                prefixIcon: const Icon(Icons.lock_outline, size: 18, color: AppColors.onSurfaceVariant),
                hintText: 'Your password',
                hintStyle: AppTypography.bodyMedium.copyWith(color: AppColors.outline),
                border: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(10),
                  borderSide: const BorderSide(color: AppColors.outlineVariant),
                ),
                enabledBorder: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(10),
                  borderSide: const BorderSide(color: AppColors.outlineVariant),
                ),
              ),
            ),
            if (authState.errorMessage != null) ...[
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
                  authState.errorMessage!,
                  style: AppTypography.labelSmall.copyWith(color: AppColors.primary, fontSize: 11),
                ),
              ),
            ],
            const SizedBox(height: 12),
            SizedBox(
              width: double.infinity,
              height: 48,
              child: ElevatedButton.icon(
                onPressed: isAuthenticating
                    ? null
                    : () async {
                        HapticFeedback.lightImpact();
                        final success = await ref.read(authStateProvider.notifier).login(
                              email: _emailController.text,
                              password: _passwordController.text,
                            );
                        if (mounted) {
                          if (success) {
                            _passwordController.clear();
                            ScaffoldMessenger.of(context).showSnackBar(
                              const SnackBar(
                                content: Text('Account connected! Routines synchronized.'),
                                backgroundColor: AppColors.success,
                                duration: Duration(seconds: 2),
                              ),
                            );
                          }
                        }
                      },
                icon: isAuthenticating
                    ? const SizedBox(
                        width: 16,
                        height: 16,
                        child: CircularProgressIndicator(strokeWidth: 2, color: AppColors.onPrimary),
                      )
                    : const Icon(Icons.login, size: 18),
                label: Text(isAuthenticating ? 'Connecting...' : 'Connect Web Account'),
                style: ElevatedButton.styleFrom(
                  backgroundColor: AppColors.primary,
                  foregroundColor: AppColors.onPrimary,
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
