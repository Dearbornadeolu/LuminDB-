import React, { useEffect } from 'react';
import { Database, Table as TableIcon, ChevronDown, RefreshCw } from 'lucide-react';
import { useAppStore } from '../../stores/appStore';
import { fetchAPI } from '../../api/client';
import type { Schema, Table } from '../../types';

export const Sidebar: React.FC = () => {
  const { 
    schemas, setSchemas, 
    currentSchema, setCurrentSchema,
    tables, setTables,
    currentTable, setCurrentTable,
    isLoading, setLoading,
    setError 
  } = useAppStore();

  useEffect(() => {
    loadSchemas();
  }, []);

  useEffect(() => {
    if (currentSchema) {
      loadTables(currentSchema);
    }
  }, [currentSchema]);

  const loadSchemas = async () => {
    setLoading(true);
    try {
      const data = await fetchAPI<Schema[]>('/schemas');
      setSchemas(data);
      if (data.length > 0 && !currentSchema) {
        const publicSchema = data.find(s => s.name === 'public');
        setCurrentSchema(publicSchema ? 'public' : data[0].name);
      }
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const loadTables = async (schema: string) => {
    setLoading(true);
    try {
      const data = await fetchAPI<Table[]>(`/schemas/${schema}/tables`);
      setTables(data);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const handleTableClick = async (tableName: string) => {
    setCurrentTable(tableName);
    // Loading of metadata happens in the MainContent component normally via hook or effect
  };

  return (
    <div className="w-64 h-full bg-bg-secondary border-r border-border-default flex flex-col select-none shadow-sm z-10 relative">
      <div className="p-4 border-b border-border-default flex items-center justify-between">
        <div className="flex items-center gap-2">
          <h1 className="font-bold text-xl text-text-primary tracking-tight">LuminDB</h1>
        </div>
        <button 
          onClick={loadSchemas}
          className="text-text-muted hover:text-lumin-primary transition-colors"
          title="Refresh Schemas"
        >
          <RefreshCw size={16} className={isLoading ? 'animate-spin' : ''} />
        </button>
      </div>

      <div className="p-4">
        <label className="text-xs font-semibold text-text-muted uppercase tracking-wider mb-2 block">
          Schema
        </label>
        <div className="relative group">
          <select 
            value={currentSchema || ''}
            onChange={(e) => setCurrentSchema(e.target.value)}
            className="w-full bg-bg-elevated text-text-primary rounded-md px-3 py-2 appearance-none border border-border-default focus:border-lumin-primary outline-none transition-all cursor-pointer"
          >
            {schemas.map(s => (
              <option key={s.name} value={s.name}>{s.name}</option>
            ))}
          </select>
          <ChevronDown size={14} className="absolute right-3 top-3 text-text-muted pointer-events-none group-focus-within:text-lumin-primary" />
        </div>
      </div>

      <div className="flex-1 overflow-y-auto px-2 py-2 custom-scrollbar">
        <label className="px-2 text-xs font-semibold text-text-muted uppercase tracking-wider mb-2 block">
          Tables
        </label>
        <div className="space-y-0.5">
          {tables.map(t => (
            <button
              key={t.name}
              onClick={() => handleTableClick(t.name)}
              className={`w-full flex items-center gap-2 px-3 py-2 rounded-md text-sm transition-all border ${
                currentTable === t.name 
                  ? 'bg-blue-50 text-lumin-primary font-medium border-blue-100 shadow-sm' 
                  : 'text-text-secondary hover:bg-bg-elevated hover:text-text-primary border-transparent'
              }`}
            >
              <TableIcon size={16} className={currentTable === t.name ? 'text-lumin-primary' : 'text-text-muted'} />
              <span className={`truncate ${currentTable === t.name ? 'font-semibold' : 'font-medium'}`}>{t.name}</span>
            </button>
          ))}
          {tables.length === 0 && !isLoading && (
            <div className="px-3 py-4 text-center">
              <p className="text-xs text-text-muted italic">No tables found</p>
            </div>
          )}
        </div>
      </div>

      <div className="p-4 border-t border-border-default bg-bg-elevated/30">
        <div className="flex items-center gap-3 text-sm text-text-secondary">
          <Database size={16} />
          <span className="truncate font-mono text-xs">PostgreSQL Connected</span>
        </div>
      </div>
    </div>
  );
};
