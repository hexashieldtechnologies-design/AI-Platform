"use client";

import * as React from "react";

import { Card, CardContent } from "@/components/ui/card";
import { ExplorationGraph } from "@/components/exploration-graph";
import { api } from "@/lib/api";
import type { Edge, TaskNode } from "@/lib/types";

// Attack journey view: the same exploration graph data reshaped into the
// attack progression only — Start (the domain the operator handed over) →
// attack intents → facts → findings. Digests and hints are folded out so the
// drawing reads left-to-right as "what was attacked, in what order, what came
// out of it". Edge colors already encode the relation (spawns/derived_from/
// yields/proves) in ExplorationGraph.
function journeyNodes(ns: TaskNode[]): TaskNode[] {
  return ns.filter((n) => {
    if (n.type === "digest") return false; // folded digests hide the underlying intents/facts
    if (n.type === "hint") return false;
    return true;
  });
}

function journeyEdges(es: Edge[]): Edge[] {
  return es.filter((e) => e.rel !== "covers"); // digest-structural edges never appear in the journey
}

export function AttackJourneyTab({ taskId }: { taskId: string }) {
  const [nodes, setNodes] = React.useState<TaskNode[]>([]);
  const [edges, setEdges] = React.useState<Edge[]>([]);
  const sigRef = React.useRef("");

  React.useEffect(() => {
    let cancelled = false;
    sigRef.current = ""; // task switch: force the next refresh
    const load = () => {
      api
        .explorationGraph(taskId)
        .then((g) => {
          if (cancelled) return;
          const ns = journeyNodes(g.nodes ?? []);
          const es = journeyEdges(g.edges ?? []).filter(
            (e) => ns.some((n) => n.id === e.src) && ns.some((n) => n.id === e.dst),
          );
          const sig = JSON.stringify([
            ns.map((n) => [n.id, n.type, n.state, n.priority, n.payload]),
            es.map((e) => [e.src, e.dst, e.rel]),
          ]);
          if (sig === sigRef.current) return; // unchanged → do not rebuild
          sigRef.current = sig;
          setNodes(ns);
          setEdges(es);
        })
        .catch(() => {
          /* keep last good data */
        });
    };
    load();
    const timer = window.setInterval(load, 20000);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [taskId]);

  return (
    <div className="space-y-2">
      <p className="text-xs text-muted-foreground">
        Attack journey: <span className="font-medium text-slate-600 dark:text-slate-300">Start</span> (the domain you
        handed over) → <span className="font-medium text-blue-600 dark:text-blue-400">Intents</span> (each attack the
        agent decided to run) → <span className="font-medium text-amber-600 dark:text-amber-400">Facts</span> (what each
        request revealed) → <span className="font-medium text-rose-600 dark:text-rose-400">Findings</span>
        (confirmed vulnerabilities). Click a node for its full evidence.
      </p>
      <Card>
        <CardContent className="p-0">
          <ExplorationGraph nodes={nodes} edges={edges} className="h-[72vh]" />
        </CardContent>
      </Card>
    </div>
  );
}
