// Copyright 2025, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

import React, { useState, useEffect } from "react";
import { RpcApi } from "@/app/store/wshclientapi";
import { TabRpcClient } from "@/app/store/wshrpcutil";
import { Button } from "@/app/element/button";
import { makeIconClass } from "@/util/util";
import * as util from "@/util/util";

type SyncProvider = "github" | "google_drive" | "";

interface SyncConfig {
    provider: SyncProvider;
    enabled: boolean;
    autoSync: boolean;
    syncInterval: number;
    githubRepo?: string;
    githubToken?: string;
    googleDriveFileId?: string;
    googleDriveToken?: string;
}

export const ConfigSync = React.memo(() => {
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [success, setSuccess] = useState<string | null>(null);
    const [config, setConfig] = useState<SyncConfig>({
        provider: "",
        enabled: false,
        autoSync: false,
        syncInterval: 60,
    });
    const [isEditing, setIsEditing] = useState(false);

    useEffect(() => {
        loadConfig();
    }, []);

    const loadConfig = async () => {
        try {
            // @ts-ignore - Type will be generated
            const result = await RpcApi.GetSyncConfigCommand(TabRpcClient);
            setConfig({
                provider: result.config.provider as SyncProvider,
                enabled: result.config.enabled,
                autoSync: result.config.autoSync,
                syncInterval: result.config.syncInterval,
                githubRepo: result.config.githubRepo,
                githubToken: result.config.githubToken ? "***" : undefined,
                googleDriveFileId: result.config.googleDriveFileId,
                googleDriveToken: result.config.googleDriveToken ? "***" : undefined,
            });
        } catch (err) {
            console.error("Error loading sync config:", err);
        }
    };

    const handleSave = async () => {
        setLoading(true);
        setError(null);
        setSuccess(null);
        try {
            // Encrypt tokens if they're new (not "***")
            let githubToken = config.githubToken;
            let googleDriveToken = config.googleDriveToken;

            if (githubToken && githubToken !== "***") {
                // Encrypt token using ElectronEncryptCommand
                const encryptResult = await RpcApi.ElectronEncryptCommand(TabRpcClient, {
                    plaintext: githubToken,
                });
                githubToken = encryptResult.ciphertext;
            } else if (githubToken === "***") {
                // Keep existing encrypted token
                githubToken = config.githubToken;
            }

            if (googleDriveToken && googleDriveToken !== "***") {
                const encryptResult = await RpcApi.ElectronEncryptCommand(TabRpcClient, {
                    plaintext: googleDriveToken,
                });
                googleDriveToken = encryptResult.ciphertext;
            } else if (googleDriveToken === "***") {
                googleDriveToken = config.googleDriveToken;
            }

            // @ts-ignore - Type will be generated
            await RpcApi.SetSyncConfigCommand(TabRpcClient, {
                config: {
                    provider: config.provider,
                    enabled: config.enabled,
                    autoSync: config.autoSync,
                    syncInterval: config.syncInterval,
                    githubRepo: config.githubRepo || "",
                    githubToken: githubToken || "",
                    googleDriveFileId: config.googleDriveFileId || "",
                    googleDriveToken: googleDriveToken || "",
                },
            });
            setSuccess("Sync configuration saved!");
            setIsEditing(false);
            setTimeout(() => setSuccess(null), 3000);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Failed to save sync config");
        } finally {
            setLoading(false);
        }
    };

    const handleSyncUp = async () => {
        setLoading(true);
        setError(null);
        setSuccess(null);
        try {
            // @ts-ignore - Type will be generated
            await RpcApi.SyncConfigUpCommand(TabRpcClient);
            setSuccess("Config synced up successfully!");
            setTimeout(() => setSuccess(null), 3000);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Sync up failed");
        } finally {
            setLoading(false);
        }
    };

    const handleSyncDown = async () => {
        setLoading(true);
        setError(null);
        setSuccess(null);
        try {
            // @ts-ignore - Type will be generated
            await RpcApi.SyncConfigDownCommand(TabRpcClient);
            setSuccess("Config synced down successfully! Please reload the app.");
            setTimeout(() => {
                setSuccess(null);
                if (confirm("Config synced. Reload app to apply changes?")) {
                    window.location.reload();
                }
            }, 2000);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Sync down failed");
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="config-sync flex flex-col gap-2.5 p-3 border border-border rounded-lg bg-background">
            <div className="text-base font-semibold">Config Sync</div>
            <div className="text-xs text-secondary">
                Sync your configuration to GitHub or Google Drive for backup and multi-device access.
            </div>

            {!isEditing ? (
                <div className="flex flex-col gap-2">
                    <div className="flex items-center gap-2">
                        <span className="text-sm">Provider:</span>
                        <span className="text-sm font-mono">{config.provider || "Not configured"}</span>
                    </div>
                    <div className="flex items-center gap-2">
                        <span className="text-sm">Status:</span>
                        <span className={`text-sm ${config.enabled ? "text-green-500" : "text-secondary"}`}>
                            {config.enabled ? "Enabled" : "Disabled"}
                        </span>
                    </div>
                    {config.enabled && (
                        <div className="flex items-center gap-2">
                            <span className="text-sm">Auto-sync:</span>
                            <span className="text-sm">{config.autoSync ? "Yes" : "No"}</span>
                        </div>
                    )}
                    <div className="flex gap-2">
                        <Button onClick={() => setIsEditing(true)} className="flex items-center gap-2">
                            <i className={makeIconClass("gear", false)}></i>
                            Configure
                        </Button>
                        {config.enabled && (
                            <>
                                <Button onClick={handleSyncUp} disabled={loading} className="flex items-center gap-2">
                                    <i className={makeIconClass("arrow-up", false)}></i>
                                    Sync Up
                                </Button>
                                <Button onClick={handleSyncDown} disabled={loading} className="flex items-center gap-2">
                                    <i className={makeIconClass("arrow-down", false)}></i>
                                    Sync Down
                                </Button>
                            </>
                        )}
                    </div>
                </div>
            ) : (
                <div className="flex flex-col gap-3">
                    <div className="flex flex-col gap-2">
                        <label className="text-sm">Provider</label>
                        <select
                            value={config.provider}
                            onChange={(e) => setConfig({ ...config, provider: e.target.value as SyncProvider })}
                            className="px-3 py-2 border border-border rounded bg-background text-primary"
                        >
                            <option value="">Select Provider</option>
                            <option value="github">GitHub</option>
                            <option value="google_drive">Google Drive</option>
                        </select>
                    </div>

                    {config.provider === "github" && (
                        <>
                            <div className="flex flex-col gap-2">
                                <label className="text-sm">GitHub Repo (owner/repo or owner/repo:path)</label>
                                <input
                                    type="text"
                                    value={config.githubRepo || ""}
                                    onChange={(e) => setConfig({ ...config, githubRepo: e.target.value })}
                                    placeholder="username/repo or username/repo:path/to/file.json"
                                    className="px-3 py-2 border border-border rounded bg-background text-primary"
                                />
                            </div>
                            <div className="flex flex-col gap-2">
                                <label className="text-sm">GitHub Token (Personal Access Token)</label>
                                <input
                                    type="password"
                                    value={config.githubToken === "***" ? "" : config.githubToken || ""}
                                    onChange={(e) => setConfig({ ...config, githubToken: e.target.value })}
                                    placeholder={config.githubToken === "***" ? "Token already set (leave blank to keep)" : "Enter token"}
                                    className="px-3 py-2 border border-border rounded bg-background text-primary"
                                />
                            </div>
                        </>
                    )}

                    {config.provider === "google_drive" && (
                        <>
                            <div className="flex flex-col gap-2">
                                <label className="text-sm">Google Drive File ID</label>
                                <input
                                    type="text"
                                    value={config.googleDriveFileId || ""}
                                    onChange={(e) => setConfig({ ...config, googleDriveFileId: e.target.value })}
                                    placeholder="File ID from Google Drive"
                                    className="px-3 py-2 border border-border rounded bg-background text-primary"
                                />
                            </div>
                            <div className="flex flex-col gap-2">
                                <label className="text-sm">Google Drive Token (OAuth Access Token)</label>
                                <input
                                    type="password"
                                    value={config.googleDriveToken === "***" ? "" : config.googleDriveToken || ""}
                                    onChange={(e) => setConfig({ ...config, googleDriveToken: e.target.value })}
                                    placeholder={config.googleDriveToken === "***" ? "Token already set (leave blank to keep)" : "Enter token"}
                                    className="px-3 py-2 border border-border rounded bg-background text-primary"
                                />
                            </div>
                        </>
                    )}

                    {config.provider && (
                        <>
                            <div className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={config.enabled}
                                    onChange={(e) => setConfig({ ...config, enabled: e.target.checked })}
                                    className="cursor-pointer"
                                />
                                <label className="text-sm cursor-pointer">Enable Sync</label>
                            </div>
                            {config.enabled && (
                                <>
                                    <div className="flex items-center gap-2">
                                        <input
                                            type="checkbox"
                                            checked={config.autoSync}
                                            onChange={(e) => setConfig({ ...config, autoSync: e.target.checked })}
                                            className="cursor-pointer"
                                        />
                                        <label className="text-sm cursor-pointer">Auto-sync</label>
                                    </div>
                                    {config.autoSync && (
                                        <div className="flex flex-col gap-2">
                                            <label className="text-sm">Sync Interval (minutes)</label>
                                            <input
                                                type="number"
                                                value={config.syncInterval}
                                                onChange={(e) => setConfig({ ...config, syncInterval: parseInt(e.target.value) || 60 })}
                                                min="1"
                                                className="px-3 py-2 border border-border rounded bg-background text-primary"
                                            />
                                        </div>
                                    )}
                                </>
                            )}
                        </>
                    )}

                    <div className="flex gap-2">
                        <Button onClick={handleSave} disabled={loading || !config.provider} className="flex items-center gap-2">
                            Save
                        </Button>
                        <Button
                            onClick={() => {
                                setIsEditing(false);
                                loadConfig();
                            }}
                            disabled={loading}
                            className="flex items-center gap-2"
                        >
                            Cancel
                        </Button>
                    </div>
                </div>
            )}

            {error && (
                <div className="text-error text-sm p-2 bg-error/10 rounded border border-error/20">
                    <i className={makeIconClass("triangle-exclamation", false)}></i> {error}
                </div>
            )}

            {success && (
                <div className="text-green-500 text-sm p-2 bg-green-500/10 rounded border border-green-500/20">
                    <i className={makeIconClass("circle-check", false)}></i> {success}
                </div>
            )}

            {loading && (
                <div className="text-secondary text-sm">
                    <i className={makeIconClass("spinner", true)}></i> Processing...
                </div>
            )}
        </div>
    );
});

ConfigSync.displayName = "ConfigSync";

