import React from 'react';

/**
 * Defines the shape of a column for the generic table
 */
export interface ColumnDef<T> {
  accessorKey: keyof T;
  header: string;
  // Optional: A function to format the cell value
  cell?: (value: any) => React.ReactNode;
}

interface GenericTableProps<T> {
  data: T[];
  columns: ColumnDef<T>[];
}

/**
 * A generic, reusable table component styled with Tailwind.
 */
export const GenericTable = <T extends object>({
  data,
  columns,
}: GenericTableProps<T>) => {
  if (!data || data.length === 0) {
    return <div className="text-center text-gray-400 p-4">No data available.</div>;
  }

  return (
    <div className="overflow-x-auto shadow-md rounded-lg">
      <table className="min-w-full divide-y divide-gray-700 bg-gray-800">
        <thead className="bg-gray-700">
          <tr>
            {columns.map((col) => (
              <th
                key={String(col.accessorKey)}
                scope="col"
                className="px-6 py-3 text-left text-xs font-medium text-gray-300 uppercase tracking-wider"
              >
                {col.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-gray-700">
          {data.map((row, rowIndex) => (
            <tr key={rowIndex} className="hover:bg-gray-700">
              {columns.map((col, colIndex) => {
                const value = row[col.accessorKey];
                return (
                  <td
                    key={colIndex}
                    className="px-6 py-4 whitespace-nowrap text-sm text-gray-200"
                  >
                    {/* Use the cell formatter if provided, otherwise just render the value */}
                    {col.cell ? col.cell(value) : String(value)}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};