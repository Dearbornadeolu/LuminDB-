import React, { useState, useEffect } from 'react';

interface EditableCellProps {
  value: any;
  dataType?: string;
  onSave: (newValue: any) => void;
}

export const EditableCell: React.FC<EditableCellProps> = ({ value, dataType, onSave }) => {
  const [editing, setEditing] = useState(false);
  const [tempValue, setTempValue] = useState(String(value ?? ''));

  useEffect(() => {
    let initialValue = String(value ?? '');
    if (dataType && dataType.includes('timestamp') && initialValue) {
      try {
        initialValue = new Date(initialValue).toISOString().slice(0, 16);
      } catch (e) {
        // Fallback to raw if unparseable
      }
    }
    setTempValue(initialValue);
  }, [value, dataType]);

  if (!editing) {
    return (
      <div 
        onDoubleClick={() => setEditing(true)}
        className="w-full h-full cursor-text min-h-6"
      >
        {value === null ? (
          <span className="text-slate-400 italic opacity-50">NULL</span>
        ) : typeof value === 'object' ? (
          <span className="text-pink-600 font-mono text-xs">{JSON.stringify(value)}</span>
        ) : typeof value === 'boolean' ? (
          <span className="text-amber-600 font-semibold uppercase text-xs">{value.toString()}</span>
        ) : dataType?.includes('timestamp') ? (
          <span className="truncate block max-w-xs">{new Date(value).toLocaleString()}</span>
        ) : (
          <span className="truncate block max-w-xs">{String(value)}</span>
        )}
      </div>
    );
  }

  let inputType = "text";
  if (dataType?.includes('timestamp')) {
    inputType = "datetime-local";
  } else if (dataType === 'date') {
    inputType = "date";
  } else if (dataType === 'time' || dataType === 'time without time zone') {
    inputType = "time";
  } else if (['integer', 'numeric', 'bigint', 'smallint', 'real', 'double precision'].includes(dataType || '')) {
    inputType = "number";
  }

  let parsedRawValue = String(value ?? '');
  if (dataType && dataType.includes('timestamp') && parsedRawValue) {
      try { parsedRawValue = new Date(parsedRawValue).toISOString().slice(0, 16); } catch (e) {}
  }

  return (
    <input
      autoFocus
      type={inputType}
      className="absolute inset-x-0 inset-y-0 w-full h-full bg-white border-2 border-lumin-primary px-2 outline-none text-text-primary font-mono text-[13px] z-20 shadow-[0_0_0_2px_rgba(37,99,235,0.2)]"
      value={tempValue}
      onChange={(e) => setTempValue(e.target.value)}
      onBlur={() => {
        setEditing(false);
        if (tempValue !== parsedRawValue) {
          onSave(tempValue);
        }
      }}
      onKeyDown={(e) => {
        if (e.key === 'Enter') {
          setEditing(false);
          if (tempValue !== parsedRawValue) {
            onSave(tempValue);
          }
        }
        if (e.key === 'Escape') {
          setEditing(false);
          setTempValue(parsedRawValue);
        }
      }}
    />
  );
};
