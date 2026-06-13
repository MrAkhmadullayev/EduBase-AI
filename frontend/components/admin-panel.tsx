"use client";

import { FormEvent, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowLeft, RefreshCw, Save, UserPlus } from "lucide-react";

import {
  createUser,
  getAdminMetrics,
  listConfigs,
  listUsers,
  updateConfigs
} from "@/lib/api";
import { useAuth } from "@/hooks/use-auth";
import type { AdminMetrics, AuthUser, ConfigItem, Role } from "@/types/api";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue
} from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

const configDefinitions = [
  { key: "aws_access_key_id", label: "AWS Access Key ID", secret: true },
  { key: "aws_secret_access_key", label: "AWS Secret Access Key", secret: true },
  { key: "aws_region", label: "AWS Region", secret: false },
  { key: "model_id", label: "Bedrock Model ID", secret: false },
  { key: "max_tokens", label: "Max Tokens", secret: false },
  { key: "temperature", label: "Temperature", secret: false }
] as const;

type ConfigFormState = Record<string, string>;

export function AdminPanel() {
  const router = useRouter();
  const { token, user, loading } = useAuth();
  const [metrics, setMetrics] = useState<AdminMetrics | null>(null);
  const [configs, setConfigs] = useState<ConfigItem[]>([]);
  const [users, setUsers] = useState<AuthUser[]>([]);
  const [configForm, setConfigForm] = useState<ConfigFormState>({});
  const [userForm, setUserForm] = useState({
    email: "",
    password: "",
    fullName: "",
    role: "User" as Role
  });
  const [savingConfig, setSavingConfig] = useState(false);
  const [creatingUser, setCreatingUser] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  useEffect(() => {
    if (loading) {
      return;
    }
    if (!token) {
      router.replace("/login");
      return;
    }
    if (user?.role !== "Admin") {
      router.replace("/");
    }
  }, [loading, router, token, user?.role]);

  useEffect(() => {
    if (!token || user?.role !== "Admin") {
      return;
    }
    void loadAll();
    const timer = window.setInterval(() => {
      void getAdminMetrics(token).then(setMetrics).catch(() => null);
    }, 5000);
    return () => window.clearInterval(timer);
  }, [token, user?.role]);

  async function loadAll() {
    if (!token) {
      return;
    }
    setError("");
    const [nextMetrics, nextConfigs, nextUsers] = await Promise.all([
      getAdminMetrics(token),
      listConfigs(token),
      listUsers(token)
    ]);
    setMetrics(nextMetrics);
    setConfigs(nextConfigs);
    setUsers(nextUsers);
    setConfigForm(formStateFromConfigs(nextConfigs));
  }

  async function onSaveConfigs(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token) {
      return;
    }
    setError("");
    setNotice("");
    setSavingConfig(true);
    try {
      const payload = configDefinitions
        .map((definition) => ({
          key: definition.key,
          value: (configForm[definition.key] ?? "").trim(),
          isSecret: definition.secret
        }))
        .filter((item) => item.value !== "");
      if (payload.length === 0) {
        setError("Nothing to save");
        return;
      }
      const nextConfigs = await updateConfigs(token, payload);
      setConfigs(nextConfigs);
      setConfigForm(formStateFromConfigs(nextConfigs));
      setNotice("Saved");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Save failed");
    } finally {
      setSavingConfig(false);
    }
  }

  async function onCreateUser(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!token) {
      return;
    }
    setError("");
    setNotice("");
    setCreatingUser(true);
    try {
      const created = await createUser(token, userForm);
      setUsers((items) => [created, ...items]);
      setUserForm({ email: "", password: "", fullName: "", role: "User" });
      setNotice("User created");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Create failed");
    } finally {
      setCreatingUser(false);
    }
  }

  const configByKey = useMemo(() => {
    const map = new Map<string, ConfigItem>();
    for (const config of configs) {
      map.set(config.key, config);
    }
    return map;
  }, [configs]);

  if (loading || !token || user?.role !== "Admin") {
    return (
      <main className="grid min-h-dvh place-items-center text-sm text-muted-foreground">
        Loading
      </main>
    );
  }

  return (
    <main className="min-h-dvh bg-background">
      <header className="flex h-14 items-center justify-between border-b px-4 md:px-6">
        <div className="flex min-w-0 items-center gap-3">
          <Button asChild variant="ghost" size="icon" aria-label="Back">
            <Link href="/">
              <ArrowLeft />
            </Link>
          </Button>
          <div className="min-w-0">
            <div className="truncate text-sm font-semibold">Admin settings</div>
          </div>
        </div>
        <Button type="button" variant="ghost" size="icon" onClick={loadAll}>
          <RefreshCw />
        </Button>
      </header>

      <div className="mx-auto grid w-full max-w-6xl gap-6 px-4 py-6 md:px-6">
        {error ? <div className="rounded-md border px-3 py-2 text-sm">{error}</div> : null}
        {notice ? (
          <div className="rounded-md border px-3 py-2 text-sm">{notice}</div>
        ) : null}

        <MetricGrid metrics={metrics} />

        <Tabs defaultValue="config" className="gap-4">
          <TabsList>
            <TabsTrigger value="config">Configuration</TabsTrigger>
            <TabsTrigger value="users">Users</TabsTrigger>
          </TabsList>

          <TabsContent value="config">
            <form onSubmit={onSaveConfigs} className="rounded-lg border bg-card">
              <div className="grid gap-4 p-5">
                {configDefinitions.map((definition) => {
                  const item = configByKey.get(definition.key);
                  return (
                    <div
                      key={definition.key}
                      className="grid gap-2 md:grid-cols-[220px_1fr_110px] md:items-center"
                    >
                      <Label htmlFor={definition.key}>{definition.label}</Label>
                      <Input
                        id={definition.key}
                        type={definition.secret ? "password" : "text"}
                        value={configForm[definition.key] ?? ""}
                        placeholder={
                          definition.secret && item?.hasValue
                            ? "Stored"
                            : definition.label
                        }
                        onChange={(event) =>
                          setConfigForm((current) => ({
                            ...current,
                            [definition.key]: event.target.value
                          }))
                        }
                      />
                      <Badge variant="outline" className="justify-center">
                        {definition.secret ? "Secret" : "Plain"}
                      </Badge>
                    </div>
                  );
                })}
              </div>
              <Separator />
              <div className="flex justify-end p-4">
                <Button type="submit" disabled={savingConfig}>
                  <Save />
                  {savingConfig ? "Saving..." : "Save"}
                </Button>
              </div>
            </form>
          </TabsContent>

          <TabsContent value="users">
            <div className="grid gap-6 lg:grid-cols-[360px_1fr]">
              <form onSubmit={onCreateUser} className="rounded-lg border bg-card p-5">
                <div className="grid gap-4">
                  <div className="grid gap-2">
                    <Label htmlFor="fullName">Full name</Label>
                    <Input
                      id="fullName"
                      value={userForm.fullName}
                      onChange={(event) =>
                        setUserForm((current) => ({
                          ...current,
                          fullName: event.target.value
                        }))
                      }
                      required
                    />
                  </div>
                  <div className="grid gap-2">
                    <Label htmlFor="userEmail">Email</Label>
                    <Input
                      id="userEmail"
                      type="email"
                      value={userForm.email}
                      onChange={(event) =>
                        setUserForm((current) => ({
                          ...current,
                          email: event.target.value
                        }))
                      }
                      required
                    />
                  </div>
                  <div className="grid gap-2">
                    <Label htmlFor="userPassword">Password</Label>
                    <Input
                      id="userPassword"
                      type="password"
                      value={userForm.password}
                      onChange={(event) =>
                        setUserForm((current) => ({
                          ...current,
                          password: event.target.value
                        }))
                      }
                      minLength={8}
                      required
                    />
                  </div>
                  <div className="grid gap-2">
                    <Label>Role</Label>
                    <Select
                      value={userForm.role}
                      onValueChange={(value) =>
                        setUserForm((current) => ({
                          ...current,
                          role: value as Role
                        }))
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="User">User</SelectItem>
                        <SelectItem value="Admin">Admin</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <Button type="submit" disabled={creatingUser}>
                    <UserPlus />
                    {creatingUser ? "Creating..." : "Create user"}
                  </Button>
                </div>
              </form>

              <div className="rounded-lg border bg-card">
                <div className="grid gap-1 p-4">
                  {users.map((item) => (
                    <div
                      key={item.id}
                      className="grid gap-2 rounded-md px-3 py-3 md:grid-cols-[1fr_auto] md:items-center"
                    >
                      <div className="min-w-0">
                        <div className="truncate text-sm font-medium">{item.fullName}</div>
                        <div className="truncate text-xs text-muted-foreground">
                          {item.email}
                        </div>
                      </div>
                      <Badge variant="outline">{item.role}</Badge>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </TabsContent>
        </Tabs>
      </div>
    </main>
  );
}

function MetricGrid({ metrics }: { metrics: AdminMetrics | null }) {
  const items = [
    { label: "Total tokens", value: formatNumber(metrics?.totalTokens) },
    { label: "Input tokens", value: formatNumber(metrics?.totalInputTokens) },
    { label: "Output tokens", value: formatNumber(metrics?.totalOutputTokens) },
    { label: "Chat storage", value: formatBytes(metrics?.chatStorageBytes) },
    { label: "Active users", value: formatNumber(metrics?.activeUsers24h) },
    { label: "Total users", value: formatNumber(metrics?.totalUsers) },
    { label: "Chats", value: formatNumber(metrics?.totalChats) },
    { label: "Messages", value: formatNumber(metrics?.totalMessages) }
  ];

  return (
    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      {items.map((item) => (
        <Card key={item.label} className="gap-3 rounded-lg py-4 shadow-none">
          <CardHeader className="px-4">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              {item.label}
            </CardTitle>
          </CardHeader>
          <CardContent className="px-4">
            <div className="text-2xl font-semibold tracking-normal">{item.value}</div>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

function formStateFromConfigs(configs: ConfigItem[]) {
  const state: ConfigFormState = {};
  for (const definition of configDefinitions) {
    const item = configs.find((config) => config.key === definition.key);
    state[definition.key] = item?.isSecret ? "" : item?.value ?? "";
  }
  return state;
}

function formatNumber(value: number | undefined) {
  return value === undefined ? "0" : new Intl.NumberFormat("en-US").format(value);
}

function formatBytes(value: number | undefined) {
  if (!value) {
    return "0 B";
  }
  const units = ["B", "KB", "MB", "GB"];
  let next = value;
  let unit = 0;
  while (next >= 1024 && unit < units.length - 1) {
    next /= 1024;
    unit += 1;
  }
  return `${next.toFixed(next >= 10 || unit === 0 ? 0 : 1)} ${units[unit]}`;
}
