<template>
  <div class="register-page relative isolate overflow-hidden">
    <div class="register-grid" aria-hidden="true"></div>
    <div class="register-glow register-glow-a" aria-hidden="true"></div>
    <div class="register-glow register-glow-b" aria-hidden="true"></div>

    <div class="relative z-10 mx-auto grid w-full max-w-[1180px] gap-10 px-5 pt-14 pb-10 sm:px-8 sm:py-14 lg:min-h-[calc(100vh-44px)] lg:grid-cols-[minmax(0,0.88fr)_minmax(430px,0.72fr)] lg:items-center lg:gap-20 lg:px-10 lg:py-16">
      <section class="max-w-[540px]">
        <div class="flex items-center gap-3">
          <BrandMark size="lg" />
          <div>
            <p class="text-[11px] font-bold uppercase tracking-[0.2em] text-[#17191c] dark:text-white">{{ brandSiteName }}</p>
            <p class="mt-1 text-[9px] font-semibold uppercase tracking-[0.24em] text-[#8b9097]">Account Store</p>
          </div>
        </div>

        <p class="mt-10 inline-flex items-center gap-2 text-[10.5px] font-semibold uppercase tracking-[0.18em] text-[#8b9097] sm:mt-14">
          <span class="h-px w-7 bg-current opacity-45"></span>
          {{ brandSiteName }} Account
        </p>
        <h1 class="mt-4 max-w-[480px] text-[40px] font-bold leading-[1.03] tracking-[-0.055em] text-[#17191c] dark:text-white sm:text-[52px]">
          {{ t('auth.register.title') }}
        </h1>
        <p class="mt-5 max-w-[430px] text-[14px] leading-[1.75] text-[#6e737a] dark:text-white/50 sm:text-[15px]">
          {{ t('auth.register.subtitle') }}
        </p>

        <div class="mt-9 hidden max-w-[460px] gap-3 sm:grid sm:grid-cols-2 lg:grid-cols-1">
          <div class="register-feature">
            <span class="register-feature-icon"><ShieldCheck class="h-4 w-4" aria-hidden="true" /></span>
            <div>
              <p class="text-[13px] font-semibold text-[#17191c] dark:text-white">{{ t('vault.hero.trustSecure') }}</p>
              <p class="mt-0.5 text-[11px] leading-5 text-[#8b9097]">Account protection</p>
            </div>
          </div>
          <div class="register-feature">
            <span class="register-feature-icon"><Zap class="h-4 w-4" aria-hidden="true" /></span>
            <div>
              <p class="text-[13px] font-semibold text-[#17191c] dark:text-white">{{ t('vault.hero.trustFast') }}</p>
              <p class="mt-0.5 text-[11px] leading-5 text-[#8b9097]">Automatic delivery</p>
            </div>
          </div>
        </div>
      </section>

      <section class="w-full justify-self-end lg:max-w-[500px]">
        <div class="register-card relative overflow-hidden rounded-[30px] border border-black/[0.07] bg-white/88 p-6 shadow-[0_38px_100px_-52px_rgba(20,21,24,0.42),inset_0_1px_0_rgba(255,255,255,0.9)] backdrop-blur-2xl dark:border-white/10 dark:bg-[#1c1e22]/94 dark:shadow-[0_44px_110px_-40px_rgba(0,0,0,0.9)] sm:p-9">
          <div v-if="!registrationEnabled" class="py-10 text-center">
            <span class="mx-auto grid h-12 w-12 place-items-center rounded-full bg-[#f5f5f7] text-[#8b9097] dark:bg-white/[0.06]">
              <Lock class="h-5 w-5" aria-hidden="true" />
            </span>
            <p class="mt-4 text-[14px] text-[#6e737a] dark:text-white/50">{{ t('auth.register.registrationDisabled') }}</p>
            <RouterLink to="/auth/login" class="mt-5 inline-flex text-[13px] font-semibold text-[#0066cc] transition hover:text-[#004f9f]">
              {{ t('auth.register.hasAccount') }}
            </RouterLink>
          </div>

          <template v-else>
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-[10px] font-semibold uppercase tracking-[0.18em] text-[#8b9097]">{{ brandSiteName }}</p>
                <h2 class="mt-2 text-[26px] font-bold tracking-[-0.045em] text-[#17191c] dark:text-white">{{ t('auth.register.create') }}</h2>
              </div>
              <span class="mt-0.5 rounded-full border border-black/[0.06] bg-[#f5f5f7] px-3 py-1.5 text-[10px] font-semibold text-[#6e737a] dark:border-white/10 dark:bg-white/[0.06] dark:text-white/45">
                {{ t('auth.register.title') }}
              </span>
            </div>
            <p class="mt-3 text-[12.5px] leading-6 text-[#6e737a] dark:text-white/45">{{ t('auth.register.subtitle') }}</p>

            <form class="mt-7 grid gap-5" @submit.prevent="handleRegister">
              <div>
                <label class="register-label">
                  <Mail class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('auth.register.emailLabel') }}
                </label>
                <div v-if="emailDomainSelectionRequired" class="grid gap-2 sm:grid-cols-[minmax(0,1fr)_minmax(9rem,auto)]">
                  <Input
                    v-model="emailLocalPart"
                    type="text"
                    required
                    autocomplete="username"
                    class="register-input h-12"
                    :class="{ 'ring-2 ring-destructive/45': formValidation.hasError('email') }"
                    :placeholder="t('auth.register.emailLocalPlaceholder')"
                    @blur="touchRegistrationEmail"
                  />
                  <Select v-model="selectedEmailDomain" @update:model-value="touchRegistrationEmail">
                    <SelectTrigger class="register-input h-12 w-full" :class="{ 'ring-2 ring-destructive/45': formValidation.hasError('email') }">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem v-for="domain in allowedEmailDomains" :key="domain" :value="domain">@{{ domain }}</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <Input
                  v-else
                  v-model="email"
                  type="email"
                  required
                  class="register-input h-12"
                  :class="{ 'ring-2 ring-destructive/45': formValidation.hasError('email') }"
                  :placeholder="t('auth.register.emailPlaceholder')"
                  @blur="touchRegistrationEmail"
                />
                <p v-if="formValidation.hasError('email')" class="register-help text-destructive">{{ formValidation.getError('email') }}</p>
                <p v-else-if="emailDomainSelectionRequired" class="register-help">{{ t('auth.register.emailDomainSelectHint') }}</p>
                <p v-else-if="emailDomainAllowlistEnabled" class="register-help">
                  {{ allowedEmailDomains.length > 0
                    ? t('auth.register.allowedEmailDomainsHint', { domains: allowedEmailDomainsText })
                    : t('auth.register.noAllowedEmailDomainsHint') }}
                </p>
              </div>

              <div>
                <label class="register-label">
                  <Lock class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('auth.register.passwordLabel') }}
                </label>
                <div class="relative">
                  <Input
                    v-model="password"
                    :type="showPassword ? 'text' : 'password'"
                    required
                    class="register-input h-12 pr-12"
                    :class="{ 'ring-2 ring-destructive/45': formValidation.hasError('password') }"
                    :placeholder="t('auth.register.passwordPlaceholder')"
                    @blur="formValidation.touchField('password', password)"
                  />
                  <button
                    type="button"
                    class="absolute right-2.5 top-1/2 grid h-8 w-8 -translate-y-1/2 place-items-center rounded-full text-[#8b9097] transition hover:bg-black/[0.04] hover:text-[#17191c] dark:hover:bg-white/[0.07] dark:hover:text-white"
                    :aria-label="showPassword ? t('auth.common.hidePassword') : t('auth.common.showPassword')"
                    @click="showPassword = !showPassword"
                  >
                    <EyeOff v-if="showPassword" class="h-4 w-4" aria-hidden="true" /><Eye v-else class="h-4 w-4" aria-hidden="true" />
                  </button>
                </div>
                <p v-if="formValidation.hasError('password')" class="register-help text-destructive">{{ formValidation.getError('password') }}</p>
                <div v-if="password && !formValidation.hasError('password')" class="mt-2.5 flex items-center gap-2.5">
                  <div class="flex flex-1 gap-1.5">
                    <div class="h-1 flex-1 rounded-full transition-colors" :class="passwordStrength === 'weak' ? 'bg-destructive' : passwordStrength === 'medium' ? 'bg-warm' : 'bg-success'" />
                    <div class="h-1 flex-1 rounded-full transition-colors" :class="passwordStrength === 'medium' ? 'bg-warm' : passwordStrength === 'strong' ? 'bg-success' : 'bg-muted'" />
                    <div class="h-1 flex-1 rounded-full transition-colors" :class="passwordStrength === 'strong' ? 'bg-success' : 'bg-muted'" />
                  </div>
                  <span class="text-[10.5px] font-semibold" :class="passwordStrength === 'weak' ? 'text-destructive' : passwordStrength === 'medium' ? 'text-warm' : 'text-success'">
                    {{ t(`formValidation.passwordStrength.${passwordStrength}`) }}
                  </span>
                </div>
              </div>

              <div v-if="emailVerificationEnabled && sendCodeCaptchaEnabled">
                <label class="register-label">
                  <ShieldCheck class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('auth.common.captchaLabel') }}
                </label>
                <ImageCaptcha
                  v-if="captchaProvider === 'image'"
                  ref="imageCaptchaRef"
                  v-model="captchaPayload"
                  :disabled="sending || countdown > 0"
                  @config-stale="handleCaptchaConfigStale"
                />
                <TurnstileCaptcha
                  v-else-if="captchaProvider === 'turnstile'"
                  ref="turnstileRef"
                  v-model="turnstileToken"
                  :site-key="turnstileSiteKey"
                />
              </div>

              <div v-if="emailVerificationEnabled">
                <label class="register-label">
                  <ShieldCheck class="h-3.5 w-3.5" aria-hidden="true" /> {{ t('auth.register.codeLabel') }}
                </label>
                <div class="flex gap-2.5">
                  <Input
                    v-model="code"
                    type="text"
                    required
                    class="register-input h-12 min-w-0 flex-1"
                    :placeholder="t('auth.register.codePlaceholder')"
                  />
                  <Button type="button" variant="secondary" class="h-12 shrink-0 whitespace-nowrap rounded-[14px] px-5 text-[12px] font-semibold" :disabled="sending || countdown > 0" @click="handleSendCode">
                    {{ countdown > 0 ? t('auth.common.countdown', { seconds: countdown }) : t('auth.common.sendCode') }}
                  </Button>
                </div>
              </div>

              <label class="flex items-start gap-3 rounded-[16px] border border-black/[0.055] bg-[#f5f5f7]/80 px-4 py-3.5 text-[12px] leading-6 text-[#6e737a] dark:border-white/10 dark:bg-white/[0.04] dark:text-white/45">
                <input v-model="agreed" type="checkbox" class="mt-0.5 h-4 w-4 shrink-0 accent-[#17191c] dark:accent-white" />
                <span>
                  {{ t('auth.register.agreementPrefix') }}
                  <RouterLink to="/privacy" target="_blank" rel="noopener noreferrer" class="font-semibold text-[#0066cc] hover:underline">{{ t('footer.privacy') }}</RouterLink>
                  {{ t('auth.register.agreementAnd') }}
                  <RouterLink to="/terms" target="_blank" rel="noopener noreferrer" class="font-semibold text-[#0066cc] hover:underline">{{ t('footer.terms') }}</RouterLink>
                </span>
              </label>

              <Alert v-if="error" variant="destructive" class="text-center">
                <AlertDescription>{{ error }}</AlertDescription>
              </Alert>

              <Button type="submit" :disabled="userAuthStore.loading || !agreed" class="h-12 w-full rounded-full bg-[#17191c] text-[13px] font-semibold text-white shadow-[0_18px_32px_-20px_rgba(0,0,0,0.7)] transition hover:-translate-y-px hover:bg-[#2a2c31] disabled:translate-y-0 disabled:bg-[#e8e8ed] disabled:text-[#a1a1a6] disabled:shadow-none dark:bg-white dark:text-[#17191c] dark:hover:bg-white/90 dark:disabled:bg-white/[0.08] dark:disabled:text-white/30">
                <UserPlus v-if="!userAuthStore.loading" class="h-4 w-4" aria-hidden="true" />
                {{ userAuthStore.loading ? t('auth.register.creating') : t('auth.register.create') }}
              </Button>
            </form>
          </template>
        </div>

        <div class="mt-5 flex justify-center">
          <RouterLink to="/auth/login" class="inline-flex items-center gap-1.5 rounded-full border border-black/[0.06] bg-white/60 px-4 py-2.5 text-[12px] font-medium text-[#5d6269] shadow-sm backdrop-blur-xl transition hover:-translate-y-px hover:bg-white hover:text-[#17191c] dark:border-white/10 dark:bg-white/[0.05] dark:text-white/50 dark:hover:bg-white/[0.09] dark:hover:text-white">
            {{ t('auth.register.hasAccount') }}
            <ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
          </RouterLink>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowRight, Mail, Lock, ShieldCheck, Eye, EyeOff, UserPlus, Zap } from 'lucide-vue-next'
import ImageCaptcha from '../../../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../../../components/captcha/TurnstileCaptcha.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import BrandMark from '../../../components/storefront/BrandMark.vue'
import { useRegister } from '../../../composables/useRegister'

const { t } = useI18n()

const {
  userAuthStore, brandSiteName,
  email, emailLocalPart, selectedEmailDomain, password, showPassword, code, agreed,
  passwordStrength, error, sending, countdown,
  captchaPayload, turnstileToken, imageCaptchaRef, turnstileRef,
  captchaProvider, sendCodeCaptchaEnabled, turnstileSiteKey,
  registrationEnabled, emailVerificationEnabled,
  emailDomainAllowlistEnabled, allowedEmailDomains, allowedEmailDomainsText, emailDomainSelectionRequired,
  touchRegistrationEmail, formValidation, handleCaptchaConfigStale, handleSendCode, handleRegister,
} = useRegister()

// imageCaptchaRef / turnstileRef 仅通过字符串模板 ref 绑定，显式标记避免 noUnusedLocals 误报。
void imageCaptchaRef
void turnstileRef
</script>

<style scoped>
.register-page {
  min-height: 100vh;
  background:
    radial-gradient(ellipse at 12% 8%, rgba(0, 113, 227, 0.1), transparent 34%),
    radial-gradient(ellipse at 88% 82%, rgba(226, 56, 47, 0.08), transparent 32%),
    linear-gradient(180deg, #fbfbfd 0%, #f5f5f7 54%, #eeeef1 100%);
}

.vault-tokens .register-page {
  min-height: calc(100vh - 44px);
}

@media (max-width: 833px) {
  .vault-tokens .register-page {
    min-height: calc(100vh - 48px);
  }
}

.dark .register-page {
  background:
    radial-gradient(ellipse at 12% 8%, rgba(0, 113, 227, 0.12), transparent 34%),
    radial-gradient(ellipse at 88% 82%, rgba(226, 56, 47, 0.1), transparent 32%),
    linear-gradient(180deg, #0c0d0f 0%, #111214 54%, #15171a 100%);
}

.register-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(17, 19, 22, 0.028) 1px, transparent 1px),
    linear-gradient(90deg, rgba(17, 19, 22, 0.028) 1px, transparent 1px);
  background-size: 52px 52px;
  mask-image: radial-gradient(ellipse at 50% 28%, black 0%, transparent 72%);
  pointer-events: none;
}

.dark .register-grid {
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.035) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.035) 1px, transparent 1px);
}

.register-glow {
  position: absolute;
  border-radius: 999px;
  filter: blur(80px);
  pointer-events: none;
}

.register-glow-a {
  top: 12%;
  left: -8%;
  width: 330px;
  height: 330px;
  background: rgba(0, 113, 227, 0.08);
}

.register-glow-b {
  right: -6%;
  bottom: 5%;
  width: 280px;
  height: 280px;
  background: rgba(226, 56, 47, 0.07);
}

.register-feature {
  display: flex;
  align-items: center;
  gap: 13px;
  padding: 13px 0;
  border-top: 1px solid rgba(17, 19, 22, 0.055);
}

.dark .register-feature {
  border-color: rgba(255, 255, 255, 0.07);
}

.register-feature-icon {
  display: grid;
  width: 36px;
  height: 36px;
  flex: none;
  place-items: center;
  border-radius: 11px;
  background: rgba(255, 255, 255, 0.7);
  box-shadow: inset 0 0 0 1px rgba(17, 19, 22, 0.055);
  color: #5d6269;
}

.dark .register-feature-icon {
  background: rgba(255, 255, 255, 0.055);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.08);
  color: rgba(255, 255, 255, 0.55);
}

.register-label {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-bottom: 8px;
  color: #5d6269;
  font-size: 11.5px;
  font-weight: 600;
}

.dark .register-label {
  color: rgba(255, 255, 255, 0.48);
}

.register-input {
  border-radius: 14px;
  border-color: rgba(17, 19, 22, 0.075);
  background: #f5f5f7;
  font-size: 13px;
  transition: border-color 180ms ease, background 180ms ease, box-shadow 180ms ease;
}

.register-input:focus,
.register-input:focus-within {
  border-color: rgba(0, 102, 204, 0.38);
  background: #fff;
  box-shadow: 0 0 0 4px rgba(0, 102, 204, 0.08);
}

.dark .register-input {
  border-color: rgba(255, 255, 255, 0.09);
  background: rgba(255, 255, 255, 0.055);
}

.dark .register-input:focus,
.dark .register-input:focus-within {
  border-color: rgba(90, 162, 255, 0.42);
  background: rgba(255, 255, 255, 0.075);
  box-shadow: 0 0 0 4px rgba(90, 162, 255, 0.1);
}

.register-help {
  margin-top: 7px;
  color: #8b9097;
  font-size: 11px;
  line-height: 1.55;
}

.dark .register-help {
  color: rgba(255, 255, 255, 0.35);
}

@media (prefers-reduced-motion: reduce) {
  .register-page *,
  .register-page *::before,
  .register-page *::after {
    animation-duration: 0.001ms !important;
    transition-duration: 0.001ms !important;
  }
}
</style>
