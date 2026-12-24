interface StatCardProps { label: string; value: string; detail: string; accent: string }
export function StatCard({ label, value, detail, accent }: StatCardProps) {
  return <article className="rounded-2xl border border-white/10 bg-white/[0.04] p-5 shadow-xl shadow-black/10"><div className={`mb-5 h-1 w-10 rounded-full ${accent}`} /><p className="text-sm text-slate-400">{label}</p><p className="mt-2 text-3xl font-semibold tracking-tight text-white">{value}</p><p className="mt-2 text-xs text-slate-500">{detail}</p></article>
}
