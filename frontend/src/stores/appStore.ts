import { create } from 'zustand';
import type { Schema, Table, TableMetadata } from '../types';

interface AppState {
  schemas: Schema[];
  currentSchema: string | null;
  tables: Table[];
  currentTable: string | null;
  tableMetadata: TableMetadata | null;
  rows: any[];
  isLoading: boolean;
  error: string | null;

  setSchemas: (schemas: Schema[]) => void;
  setCurrentSchema: (schema: string | null) => void;
  setTables: (tables: Table[]) => void;
  setCurrentTable: (table: string | null) => void;
  setTableMetadata: (meta: TableMetadata | null) => void;
  setRows: (rows: any[]) => void;
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
}

export const useAppStore = create<AppState>((set) => ({
  schemas: [],
  currentSchema: null,
  tables: [],
  currentTable: null,
  tableMetadata: null,
  rows: [],
  isLoading: false,
  error: null,

  setSchemas: (schemas) => set({ schemas }),
  setCurrentSchema: (currentSchema) => set({ currentSchema }),
  setTables: (tables) => set({ tables }),
  setCurrentTable: (currentTable) => set({ currentTable, tableMetadata: null, rows: [] }),
  setTableMetadata: (tableMetadata) => set({ tableMetadata }),
  setRows: (rows) => set({ rows }),
  setLoading: (isLoading) => set({ isLoading }),
  setError: (error) => set({ error }),
}));
