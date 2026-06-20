// YakCloud API gateway — the single inbound door (TypeScript / BFF tier).
//
// Tagged scope:shared / type:app: as the composition root it may import capability
// ports (@yakcloud/contracts) and application/feature/adapter libs, and wire them
// together. It must NOT contain business logic — it authenticates, rate-limits,
// replays idempotency keys, does coarse authz, and routes to services over Connect.
import { CONTRACTS_PLACEHOLDER } from '@yakcloud/contracts';

export function bootstrap(): void {
  // eslint-disable-next-line no-console
  console.log('yakcloud gateway — scaffold; contracts wired:', CONTRACTS_PLACEHOLDER);
}

bootstrap();
