import React, { useEffect, useState } from 'react';
import { apiRequest } from '../../services/api';
import { PolicyVersion } from '../../types';
import { formatDateIST } from '../../utils/format';
import { LoadingPanel } from '../../components/UI';

export function LegalPage({ policyType }: { policyType: PolicyVersion['policy_type'] }) {
  const [policy, setPolicy] = useState<PolicyVersion | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(true);
    apiRequest<PolicyVersion[]>('/public/policies')
      .then((list) => {
        const found = (list || []).find((p) => p.policy_type === policyType) || null;
        setPolicy(found);
      })
      .finally(() => setLoading(false));
  }, [policyType]);

  if (loading) return <div className="mx-auto max-w-4xl px-4 py-12"><LoadingPanel /></div>;

  return (
    <div className="mx-auto max-w-4xl px-4 py-14 sm:px-6 lg:px-8">
      <div className="card-sharp border-t-4 border-t-[#0009F2] p-8 hero-rise">
        <p className="eyebrow-mono"><span className="normal-case">TyloSolution</span> Governance</p>
        <h1 className="mt-2 font-heading text-3xl sm:text-4xl font-medium tracking-[-0.03em]">{policy?.title || policyType.replace(/_/g, ' ')}</h1>
        {policy && (
          <p className="mt-2 text-xs text-charcoal/60 dark:text-white/60">
            Version {policy.version} • Effective from {formatDateIST(policy.effective_from)}
          </p>
        )}
        <div className="mt-6 border-t border-charcoal/10 pt-6 text-sm leading-relaxed whitespace-pre-line text-charcoal/85 dark:border-charcoal-border dark:text-white/85">
          {policy?.content_markdown || 'Policy document is currently unavailable.'}
        </div>
      </div>
    </div>
  );
}
