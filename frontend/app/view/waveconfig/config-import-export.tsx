// Copyright 2025, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

import React, { useState, useRef } from "react";
import { RpcApi } from "@/app/store/wshclientapi";
import { TabRpcClient } from "@/app/store/wshrpcutil";
import { Button } from "@/app/element/button";
import { makeIconClass } from "@/util/util";
import * as util from "@/util/util";

export const ConfigImportExport = React.memo(() => {
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [success, setSuccess] = useState<string | null>(null);
    const fileInputRef = useRef<HTMLInputElement>(null);

    const handleExport = async () => {
        setLoading(true);
        setError(null);
        setSuccess(null);
        try {
            const result = await RpcApi.ExportConfigCommand(TabRpcClient);
            // @ts-ignore - Type will be generated
            const jsonData = atob(result.data64);
            const blob = new Blob([jsonData], { type: "application/json" });
            const url = URL.createObjectURL(blob);
            const a = document.createElement("a");
            a.href = url;
            const dateStr = new Date().toISOString().split("T")[0];
            a.download = `waveterm-config-${dateStr}.json`;
            document.body.appendChild(a);
            a.click();
            document.body.removeChild(a);
            URL.revokeObjectURL(url);
            setSuccess("Config exported successfully!");
            setTimeout(() => setSuccess(null), 3000);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Export failed");
        } finally {
            setLoading(false);
        }
    };

    const handleImport = async (file: File) => {
        setLoading(true);
        setError(null);
        setSuccess(null);
        try {
            const text = await file.text();
            // Validate JSON
            try {
                JSON.parse(text);
            } catch (e) {
                throw new Error("Invalid JSON file");
            }
            const base64 = btoa(text);
            // @ts-ignore - Type will be generated
            await RpcApi.ImportConfigCommand(TabRpcClient, {
                data64: base64,
                createbackup: true,
            });
            setSuccess("Config imported successfully! Please reload the app.");
            setTimeout(() => {
                setSuccess(null);
                // Optionally reload
                if (confirm("Config imported. Reload app to apply changes?")) {
                    window.location.reload();
                }
            }, 2000);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Import failed");
        } finally {
            setLoading(false);
            if (fileInputRef.current) {
                fileInputRef.current.value = "";
            }
        }
    };

    const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
        const file = e.target.files?.[0];
        if (file) {
            handleImport(file);
        }
    };

    return (
        <div className="config-import-export flex flex-col gap-2.5 p-3 border border-border rounded-lg bg-background">
            <div className="text-base font-semibold">Import / Export Configuration</div>
            <div className="text-xs text-secondary">
                Export your configuration to backup or share between machines. Secrets are not included in exports.
            </div>

            <div className="flex flex-col @w600:flex-row gap-2">
                <Button
                    onClick={handleExport}
                    disabled={loading}
                    className="flex items-center gap-2"
                >
                    <i className={makeIconClass("download", false)}></i>
                    Export Config
                </Button>

                <div className="flex items-center gap-2">
                    <input
                        ref={fileInputRef}
                        type="file"
                        accept=".json"
                        onChange={handleFileSelect}
                        disabled={loading}
                        className="hidden"
                        id="config-import-input"
                    />
                    <Button
                        onClick={() => fileInputRef.current?.click()}
                        disabled={loading}
                        className="flex items-center gap-2"
                    >
                        <i className={makeIconClass("upload", false)}></i>
                        Import Config
                    </Button>
                </div>
            </div>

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

ConfigImportExport.displayName = "ConfigImportExport";


