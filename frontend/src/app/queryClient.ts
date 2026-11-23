import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import { ApiError, ContractError } from "../shared/api/client";
import { meQueryKey } from "../shared/auth/session";

/** A 401 from any endpoint means the session ended: forget the principal so guards redirect. */
export function createQueryClient(): QueryClient {
  const expireOn401 = (err: unknown) => {
    if (err instanceof ApiError && err.status === 401 && err.code === "unauthenticated") {
      client.setQueryData(meQueryKey, null);
    }
  };
  const client: QueryClient = new QueryClient({
    queryCache: new QueryCache({
      onError: (err, query) => {
        if (query.queryKey[0] !== meQueryKey[0]) expireOn401(err);
      },
    }),
    mutationCache: new MutationCache({ onError: expireOn401 }),
    defaultOptions: {
      queries: {
        retry: (count, err) => !(err instanceof ApiError) && !(err instanceof ContractError) && count < 2,
        refetchOnWindowFocus: false,
      },
    },
  });
  return client;
}
