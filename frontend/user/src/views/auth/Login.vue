<template>
  <div class="auth-page relative flex min-h-screen flex-col overflow-hidden bg-background text-foreground theme-auth-page">
    <div class="auth-grid" aria-hidden="true"></div>
    <div class="auth-glow auth-glow-primary" aria-hidden="true"></div>
    <div class="auth-glow auth-glow-secondary" aria-hidden="true"></div>

    <main class="relative z-10 flex flex-1 items-center justify-center px-4 pb-14 pt-14 sm:px-6 sm:pb-20 sm:pt-16">
      <div class="w-full max-w-[470px]">
        <div class="mb-3 flex items-center justify-between px-1">
          <RouterLink
            to="/"
            class="inline-flex items-center gap-1.5 text-[12px] font-medium text-[#6e737a] transition hover:text-[#17191c] dark:text-white/45 dark:hover:text-white"
          >
            <ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
            {{ t('auth.login.backHome') }}
          </RouterLink>
          <span class="inline-flex items-center gap-1.5 rounded-full border border-black/[0.06] bg-white/55 px-3 py-1.5 text-[10.5px] font-medium text-[#7b8188] backdrop-blur-md dark:border-white/10 dark:bg-white/[0.05] dark:text-white/40">
            <ShieldCheck class="h-3.5 w-3.5 text-[#e2382f]" aria-hidden="true" />
            {{ t('vault.hero.trustSecure') }}
          </span>
        </div>

        <div class="auth-card relative overflow-hidden rounded-[30px] border border-black/[0.07] bg-white/90 p-6 shadow-[0_36px_90px_-42px_rgba(20,21,24,0.42),0_1px_0_rgba(255,255,255,0.9)_inset] backdrop-blur-2xl dark:border-white/10 dark:bg-[#1c1e22]/94 dark:shadow-[0_40px_100px_-38px_rgba(0,0,0,0.9)] sm:p-9">
          <div class="auth-card-glow" aria-hidden="true"></div>

          <div class="relative">
            <div class="flex items-center justify-center gap-3">
              <BrandMark size="lg" />
              <div class="text-left">
                <p class="text-[11px] font-bold uppercase tracking-[0.2em] text-[#17191c] dark:text-white">{{ brandSiteName }}</p>
                <p class="mt-1 text-[9px] font-semibold uppercase tracking-[0.25em] text-[#8b9097]">Account Store</p>
              </div>
            </div>

            <div class="mb-8 mt-7 text-center">
              <h1 class="text-[30px] font-bold leading-[1.05] tracking-[-0.045em] text-[#17191c] dark:text-white sm:text-[34px]">
                {{ step === 'totp' ? t('auth.login.totp.title') : t('auth.login.title') }}
              </h1>
              <p class="mx-auto mt-3 max-w-[320px] text-[13px] leading-[1.65] text-[#6e737a] dark:text-white/50">
                {{ step === 'totp' ? t('auth.login.totp.subtitle') : t('auth.login.subtitle') }}
              </p>
            </div>

        <form
          v-if="step === 'totp'"
          class="space-y-6"
          @submit.prevent="handleVerify2FA"
        >
          <div class="rounded-xl border bg-secondary px-4 py-2 text-center text-xs text-muted-foreground">
            {{ t('auth.login.totp.countdown', { seconds: challengeRemainingSeconds }) }}
          </div>

          <FormField
            v-if="totpMode === 'code'"
            :label="t('auth.login.totp.codeLabel')"
          >
            <template #default="{ id }">
              <Input
                :id="id"
                v-model="totpCode"
                inputmode="numeric"
                autocomplete="one-time-code"
                maxlength="6"
                class="h-11 text-center tracking-[0.4em]"
                :placeholder="t('auth.login.totp.codePlaceholder')"
              />
            </template>
          </FormField>

          <FormField
            v-else
            :label="t('auth.login.totp.recoveryLabel')"
          >
            <template #default="{ id }">
              <Input
                :id="id"
                v-model="recoveryCode"
                autocomplete="off"
                class="h-11"
                :placeholder="t('auth.login.totp.recoveryPlaceholder')"
              />
            </template>
          </FormField>

          <div class="text-center">
            <Button
              type="button"
              variant="link"
              class="h-auto p-0 text-xs font-normal text-muted-foreground hover:text-foreground hover:no-underline"
              @click="totpMode = totpMode === 'code' ? 'recovery' : 'code'"
            >
              {{ totpMode === 'code' ? t('auth.login.totp.useRecovery') : t('auth.login.totp.useCode') }}
            </Button>
          </div>

          <Alert v-if="error" variant="destructive" class="text-center">
            <AlertDescription>{{ error }}</AlertDescription>
          </Alert>

          <Button
            type="submit"
            :disabled="userAuthStore.loading"
            class="h-12 w-full rounded-full bg-[#17191c] font-semibold text-white shadow-[0_16px_30px_-18px_rgba(0,0,0,0.6)] hover:bg-[#2a2c31] dark:bg-white dark:text-[#17191c] dark:hover:bg-white/90"
          >
            {{ userAuthStore.loading ? t('auth.login.totp.verifying') : t('auth.login.totp.submit') }}
          </Button>

          <div class="text-center">
            <Button
              type="button"
              variant="link"
              class="h-auto p-0 text-xs font-normal text-muted-foreground hover:text-foreground hover:no-underline"
              @click="cancel2FA"
            >
              {{ t('auth.login.totp.cancel') }}
            </Button>
          </div>
        </form>

        <form
          v-else
          class="space-y-6"
          @submit.prevent="handleLogin"
        >
          <FormField
            :label="t('auth.login.emailLabel')"
            :error="formValidation.getError('email')"
          >
            <template #icon>
              <Mail class="h-3.5 w-3.5" aria-hidden="true" />
            </template>
            <template #default="{ id, hasError, describedBy }">
              <Input
                :id="id"
                v-model="email"
                type="email"
                required
                class="h-11"
                :class="{ 'ring-2 ring-destructive/50': hasError }"
                :aria-invalid="hasError"
                :aria-describedby="describedBy"
                :placeholder="t('auth.login.emailPlaceholder')"
                @blur="formValidation.touchField('email', email)"
              />
            </template>
          </FormField>

          <FormField
            :label="t('auth.login.passwordLabel')"
            :error="formValidation.getError('password')"
          >
            <template #icon>
              <Lock class="h-3.5 w-3.5" aria-hidden="true" />
            </template>
            <template #default="{ id, hasError, describedBy }">
              <div class="relative">
                <Input
                  :id="id"
                  v-model="password"
                  :type="showPassword ? 'text' : 'password'"
                  required
                  class="h-11 pr-10"
                  :class="{ 'ring-2 ring-destructive/50': hasError }"
                  :aria-invalid="hasError"
                  :aria-describedby="describedBy"
                  :placeholder="t('auth.login.passwordPlaceholder')"
                  @blur="formValidation.touchField('password', password)"
                />
                <button
                  type="button"
                  class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground transition-colors"
                  :aria-label="showPassword ? t('auth.common.hidePassword') : t('auth.common.showPassword')"
                  @click="showPassword = !showPassword"
                >
                  <EyeOff v-if="showPassword" class="h-4 w-4" aria-hidden="true" />
                  <Eye v-else class="h-4 w-4" aria-hidden="true" />
                </button>
              </div>
            </template>
          </FormField>

          <div v-if="loginCaptchaEnabled">
            <label class="mb-2 flex items-center gap-1.5 text-xs font-semibold uppercase tracking-[0.18em] text-muted-foreground">
              <ShieldCheck class="h-3.5 w-3.5 opacity-60" />
              {{ t('auth.common.captchaLabel') }}
            </label>
            <ImageCaptcha
              v-if="captchaProvider === 'image'"
              ref="imageCaptchaRef"
              v-model="captchaPayload"
              :disabled="userAuthStore.loading"
              @config-stale="handleCaptchaConfigStale"
            />
            <TurnstileCaptcha
              v-else-if="captchaProvider === 'turnstile'"
              ref="turnstileRef"
              v-model="turnstileToken"
              :site-key="turnstileSiteKey"
            />
          </div>

          <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
            <label class="inline-flex items-center gap-2">
              <input v-model="rememberMe" type="checkbox" class="h-4 w-4 rounded accent-[#e2382f]" />
              {{ t('auth.login.rememberMe') }}
            </label>
            <router-link
              v-if="emailVerificationEnabled"
              to="/auth/forgot"
              class="font-medium text-[#b82921] transition-colors hover:text-[#e2382f] dark:text-[#ff8b83] dark:hover:text-[#ff9c95]"
            >
              {{ t('auth.login.forgot') }}
            </router-link>
          </div>

          <Alert v-if="info" class="text-center border-success/40 text-success">
            <AlertDescription>{{ info }}</AlertDescription>
          </Alert>

          <Alert v-if="error" variant="destructive" class="text-center">
            <AlertDescription>{{ error }}</AlertDescription>
          </Alert>

          <Button
            type="submit"
            :disabled="userAuthStore.loading"
            class="h-12 w-full rounded-full bg-[#17191c] font-semibold text-white shadow-[0_16px_30px_-18px_rgba(0,0,0,0.6)] hover:bg-[#2a2c31] dark:bg-white dark:text-[#17191c] dark:hover:bg-white/90"
          >
            <LogIn v-if="!userAuthStore.loading" class="h-4 w-4" />
            {{ userAuthStore.loading ? t('auth.login.submitting') : t('auth.login.submit') }}
          </Button>

          <div v-if="showThirdPartyLogin" class="space-y-4 pt-1">
            <div class="flex items-center gap-3 text-[11px] uppercase tracking-[0.12em] text-muted-foreground">
              <span class="h-px flex-1 border-t border-black/[0.08] dark:border-white/10"></span>
              <span>{{ t('auth.login.socialOr') }}</span>
              <span class="h-px flex-1 border-t border-black/[0.08] dark:border-white/10"></span>
            </div>
            <div class="space-y-3">
              <div v-if="showTelegramWidget" class="space-y-2">
                <div ref="telegramWidgetRef" class="flex justify-center"></div>
                <p class="text-center text-xs text-muted-foreground">
                  {{ t('auth.login.telegramHint') }}
                </p>
              </div>
              <div v-else-if="showTelegramOidc" class="space-y-2">
                <Button type="button" variant="secondary" class="h-11 w-full font-semibold" @click="startTelegramOidc">
                  {{ t('auth.login.telegramOidcButton') }}
                </Button>
                <p class="text-center text-xs text-muted-foreground">
                  {{ t('auth.login.telegramOidcHint') }}
                </p>
              </div>
              <div v-else-if="showMiniAppLoginHint" class="space-y-2">
                <p class="text-center text-xs text-muted-foreground">
                  {{ attemptingMiniAppLogin ? t('auth.login.telegramMiniAppLoggingIn') : t('auth.login.telegramMiniAppHint') }}
                </p>
              </div>
              <div v-if="showGoogleLogin" class="space-y-2">
                <GoogleIdentityButton
                  :client-id="googleClientID"
                  :locale="googleButtonLocale"
                  :ux-mode="googleIdentityUXMode"
                  :login-uri="googleRedirectLoginURI"
                  :prepare-redirect="prepareGoogleRedirectLogin"
                  :disabled="userAuthStore.loading"
                  :loading-label="t('auth.login.googleLoading')"
                  @credential="handleGoogleCredential"
                  @error="handleGoogleScriptError"
                />
                <p class="text-center text-xs text-muted-foreground">
                  {{ t('auth.login.googleHint') }}
                </p>
              </div>
            </div>
          </div>
          <div v-if="showTelegramMiniAppEntry" class="space-y-2 pt-1">
            <p class="text-center text-xs text-muted-foreground">
              {{ t('auth.login.telegramMiniAppEntryHint') }}
            </p>
            <Button type="button" variant="secondary" class="h-11 w-full font-semibold" @click="openTelegramMiniAppEntry">
              {{ t('auth.login.telegramMiniAppEntryAction') }}
            </Button>
          </div>
        </form>
          </div>
        </div>

        <div v-if="registrationEnabled" class="mt-4 flex justify-center">
          <router-link
            to="/auth/register"
            class="inline-flex items-center gap-1.5 rounded-full border border-black/[0.07] bg-white/65 px-4 py-2.5 text-[12.5px] font-medium text-[#5d6269] shadow-sm backdrop-blur-xl transition hover:-translate-y-px hover:border-black/[0.12] hover:bg-white hover:text-[#17191c] dark:border-white/10 dark:bg-white/[0.06] dark:text-white/60 dark:hover:bg-white/10 dark:hover:text-white"
          >
            {{ t('auth.login.noAccount') }}
            <ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
          </router-link>
        </div>

        <div class="mt-6 flex flex-wrap items-center justify-center gap-x-4 gap-y-2 text-[10.5px] font-medium uppercase tracking-[0.12em] text-[#8b9097]/80 dark:text-white/35">
          <span class="inline-flex items-center gap-1.5"><ShieldCheck class="h-3.5 w-3.5" /> {{ t('vault.hero.trustSecure') }}</span>
          <span class="h-3 w-px bg-black/10 dark:bg-white/10"></span>
          <span class="inline-flex items-center gap-1.5"><Zap class="h-3.5 w-3.5" /> {{ t('vault.hero.trustFast') }}</span>
        </div>
      </div>
    </main>

    <footer class="relative z-10 pb-5 text-center text-[10px] tracking-[0.08em] text-[#8b9097]/70 dark:text-white/30">
      © {{ new Date().getFullYear() }} {{ brandSiteName }} · Secure account access
    </footer>
  </div>
</template>

<script setup lang="ts">
import ImageCaptcha from '../../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../../components/captcha/TurnstileCaptcha.vue'
import FormField from '../../components/FormField.vue'
import GoogleIdentityButton from '../../components/auth/GoogleIdentityButton.vue'
import BrandMark from '../../components/storefront/BrandMark.vue'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, ArrowRight, Mail, Lock, ShieldCheck, Eye, EyeOff, LogIn, Zap } from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useLogin } from '../../composables/useLogin'

const { t } = useI18n()

const {
  userAuthStore, brandSiteName,
  email, password, showPassword, rememberMe,
  step, totpMode, totpCode, recoveryCode, challengeRemainingSeconds, handleVerify2FA, cancel2FA,
  error, info, formValidation,
  loginCaptchaEnabled, captchaProvider, captchaPayload, turnstileToken, turnstileSiteKey,
  imageCaptchaRef, turnstileRef, handleCaptchaConfigStale,
  registrationEnabled, emailVerificationEnabled,
  showTelegramWidget, telegramWidgetRef, showTelegramOidc, startTelegramOidc,
  showMiniAppLoginHint, attemptingMiniAppLogin, showTelegramMiniAppEntry, openTelegramMiniAppEntry,
  googleClientID, googleButtonLocale, googleIdentityUXMode, googleRedirectLoginURI,
  prepareGoogleRedirectLogin, showGoogleLogin, showThirdPartyLogin,
  handleGoogleCredential, handleGoogleScriptError,
  handleLogin,
} = useLogin()

// 以下三个引用仅通过模板字符串 ref 绑定（相关逻辑在 composable 内），
// vue-tsc 不将字符串模板 ref 计为使用，这里显式标记避免 noUnusedLocals 误报。
void imageCaptchaRef
void turnstileRef
void telegramWidgetRef
</script>

<style scoped>
.auth-page {
  background:
    radial-gradient(circle at 50% -8%, rgba(226, 56, 47, 0.13), transparent 34%),
    radial-gradient(circle at 88% 74%, rgba(70, 108, 167, 0.1), transparent 34%),
    linear-gradient(180deg, #f4f5f7 0%, #eef0f2 52%, #e9ebee 100%);
}

.dark .auth-page {
  background:
    radial-gradient(circle at 50% -10%, rgba(226, 56, 47, 0.18), transparent 32%),
    radial-gradient(circle at 90% 74%, rgba(52, 105, 178, 0.1), transparent 34%),
    linear-gradient(180deg, #0b0c0e 0%, #111214 55%, #15171a 100%);
}

.auth-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(17, 19, 22, 0.032) 1px, transparent 1px),
    linear-gradient(90deg, rgba(17, 19, 22, 0.032) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: radial-gradient(ellipse at 50% 30%, black 0%, transparent 70%);
  pointer-events: none;
}

.dark .auth-grid {
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.04) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.04) 1px, transparent 1px);
}

.auth-glow {
  position: absolute;
  border-radius: 999px;
  filter: blur(28px);
  pointer-events: none;
}

.auth-glow-primary {
  top: 18%;
  left: 50%;
  width: min(52vw, 680px);
  height: 420px;
  background: radial-gradient(circle, rgba(226, 56, 47, 0.11), transparent 66%);
  transform: translateX(-50%);
}

.auth-glow-secondary {
  right: 4%;
  bottom: 8%;
  width: 280px;
  height: 280px;
  background: radial-gradient(circle, rgba(78, 109, 154, 0.09), transparent 68%);
}

.auth-card-glow {
  position: absolute;
  top: -46%;
  left: 50%;
  width: 75%;
  height: 46%;
  border-radius: 999px;
  background: radial-gradient(circle, rgba(226, 56, 47, 0.14), transparent 68%);
  filter: blur(30px);
  transform: translateX(-50%);
  pointer-events: none;
}

.auth-card :deep(input:not([type='checkbox'])) {
  height: 48px !important;
  border-radius: 13px !important;
  border-color: rgba(17, 19, 22, 0.1) !important;
  background: rgba(248, 249, 250, 0.92) !important;
  box-shadow: 0 1px 1px rgba(17, 19, 22, 0.02) inset !important;
}

.auth-card :deep(input:not([type='checkbox']):focus-visible) {
  border-color: rgba(226, 56, 47, 0.42) !important;
  background: #ffffff !important;
  box-shadow: 0 0 0 4px rgba(226, 56, 47, 0.1) !important;
}

.dark .auth-card :deep(input:not([type='checkbox'])) {
  border-color: rgba(255, 255, 255, 0.1) !important;
  background: rgba(255, 255, 255, 0.055) !important;
}

.dark .auth-card :deep(input:not([type='checkbox']):focus-visible) {
  border-color: rgba(255, 122, 112, 0.48) !important;
  background: rgba(255, 255, 255, 0.075) !important;
  box-shadow: 0 0 0 4px rgba(255, 90, 79, 0.13) !important;
}

.auth-card :deep(button[type='submit']) {
  transition:
    transform 180ms ease,
    background-color 180ms ease,
    box-shadow 180ms ease;
}

.auth-card :deep(button[type='submit']:hover:not(:disabled)) {
  transform: translateY(-1px);
}

@media (max-width: 639px) {
  .auth-grid {
    background-size: 36px 36px;
  }
}
</style>
