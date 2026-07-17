import { useQuery } from "@tanstack/vue-query";

import { queryKeys } from "@/api/queryKeys";

import { listClients } from "./api";

export function useClientsQuery() {
  return useQuery({ queryKey: queryKeys.clients.list(), queryFn: listClients });
}
