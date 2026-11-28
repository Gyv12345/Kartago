// Supabase Auth client (Google / GitHub OAuth) — credentials from env
// only. PKCE flow; the /auth/callback route completes the exchange and
// swaps the verified profile for a Kartago session via POST /auth/oauth.
import { createClient } from '@supabase/supabase-js'

const url = import.meta.env.VITE_SUPABASE_URL || ''
const anonKey = import.meta.env.VITE_SUPABASE_ANON_KEY || ''

export const supabaseConfigured = Boolean(url && anonKey)

export const supabase = createClient(url || 'https://placeholder.invalid', anonKey || 'placeholder', {
  auth: {
    flowType: 'pkce',
    detectSessionInUrl: false,
    persistSession: false,
  },
})

export async function signInWithProvider(provider) {
  const { error } = await supabase.auth.signInWithOAuth({
    provider,
    options: { redirectTo: window.location.origin + '/auth/callback' },
  })
  return error
}
