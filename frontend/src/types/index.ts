export interface Schema {
  name: string;
}

export interface Table {
  schema: string;
  name: string;
  type: string;
  isMaterialized: boolean;
}

export interface Column {
  name: string;
  dataType: string;
  isNullable: boolean;
  defaultValue: string | null;
  ordinalPosition: number;
  isPrimaryKey: boolean;
  isForeignKey: boolean;
}

export interface ForeignKey {
  constraintName: string;
  columnName: string;
  foreignSchema: string;
  foreignTable: string;
  foreignColumn: string;
}

export interface TableMetadata {
  table: Table;
  columns: Column[];
  foreignKeys: ForeignKey[];
}

export interface APIResponse<T> {
  data: T;
  meta?: {
    page: number;
    pageSize: number;
    totalRows: number;
  };
}
