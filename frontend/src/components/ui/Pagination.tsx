import React, { useMemo } from 'react';

// --- Constants ---
const ROW_LIMIT_OPTIONS = [10, 20, 30, 40, 50];
const DOTS = '...';

// --- Helper Functions ---
/**
 * Generates a range of numbers.
 * range(1, 5) -> [1, 2, 3, 4, 5]
 */
const range = (start: number, end: number) => {
  let length = end - start + 1;
  return Array.from({ length }, (_, idx) => idx + start);
};

/**
 * Custom hook to calculate the pagination range with ellipses.
 */
const usePaginationRange = ({
  totalPageCount,
  currentPage,
  siblingCount = 1, // How many page numbers to show on each side of the current page
}: {
  totalPageCount: number;
  currentPage: number;
  siblingCount?: number;
}) => {
  return useMemo(() => {
    // Pages count is determined as siblingCount + firstPage + lastPage + currentPage + 2*DOTS
    const totalPageNumbers = siblingCount + 5;

    /*
      Case 1: If the number of pages is less than the page numbers we want to show
      we return the range [1..totalPageCount]
    */
    if (totalPageNumbers >= totalPageCount) {
      return range(1, totalPageCount);
    }

    const leftSiblingIndex = Math.max(currentPage - siblingCount, 1);
    const rightSiblingIndex = Math.min(
      currentPage + siblingCount,
      totalPageCount
    );

    /*
      We do not want to show dots if there is only one position left 
      after/before the left/right page count as that would lead to [1, ..., 3]
    */
    const shouldShowLeftDots = leftSiblingIndex > 2;
    const shouldShowRightDots = rightSiblingIndex < totalPageCount - 2;

    const firstPageIndex = 1;
    const lastPageIndex = totalPageCount;

    /*
      Case 2: No left dots to show, but right dots to be shown
    */
    if (!shouldShowLeftDots && shouldShowRightDots) {
      let leftItemCount = 3 + 2 * siblingCount;
      let leftRange = range(1, leftItemCount);

      return [...leftRange, DOTS, lastPageIndex];
    }

    /*
      Case 3: No right dots to show, but left dots to be shown
    */
    if (shouldShowLeftDots && !shouldShowRightDots) {
      let rightItemCount = 3 + 2 * siblingCount;
      let rightRange = range(
        totalPageCount - rightItemCount + 1,
        totalPageCount
      );
      return [firstPageIndex, DOTS, ...rightRange];
    }

    /*
      Case 4: Both left and right dots to be shown
    */
    if (shouldShowLeftDots && shouldShowRightDots) {
      let middleRange = range(leftSiblingIndex, rightSiblingIndex);
      return [firstPageIndex, DOTS, ...middleRange, DOTS, lastPageIndex];
    }

    // This return is for TS completeness, should be unreachable
    return []; 
  }, [totalPageCount, currentPage, siblingCount]);
};


// --- Main Pagination Component ---
interface PaginationProps {
  currentPage: number;
  totalPages: number;
  totalRows: number;
  rowLimit: number;
  onPageChange: (page: number) => void;
  onRowLimitChange: (limit: number) => void;
}

export const Pagination: React.FC<PaginationProps> = ({
  currentPage,
  totalPages,
  totalRows,
  rowLimit,
  onPageChange,
  onRowLimitChange,
}) => {
  const paginationRange = usePaginationRange({ currentPage, totalPageCount: totalPages });

  // Base classes for pagination buttons
  const btnBase = "h-10 w-10 flex items-center justify-center rounded-md font-medium text-sm";
  const btnNormal = "bg-gray-700 text-gray-200 hover:bg-gray-600";
  const btnActive = "bg-teal-600 text-white";
  const btnDisabled = "text-gray-500 cursor-not-allowed";

  return (
    <div className="flex flex-col sm:flex-row items-center justify-between p-4 bg-gray-800 rounded-lg shadow space-y-4 sm:space-y-0">
      
      {/* LEFT SIDE: Row Limiter */}
      <div className="flex items-center">
        <label htmlFor="row-limit" className="text-sm font-medium text-gray-300 mr-2">
          Rows per page:
        </label>
        <select
          id="row-limit"
          value={rowLimit}
          onChange={(e) => onRowLimitChange(Number(e.target.value))}
          className="bg-gray-700 border border-gray-600 rounded-md p-2 text-white text-sm focus:outline-none focus:ring-2 focus:ring-teal-500"
        >
          {ROW_LIMIT_OPTIONS.map((limit) => (
            <option key={limit} value={limit}>
              {limit}
            </option>
          ))}
        </select>
      </div>

      {/* CENTER: Page Numbers */}
      <nav aria-label="Pagination">
        <ul className="flex items-center space-x-2">
          {/* Previous Page Button */}
          <li>
            <button
              onClick={() => onPageChange(currentPage - 1)}
              disabled={currentPage === 1}
              className={`${btnBase} ${btnNormal} ${currentPage === 1 ? btnDisabled : ''}`}
              aria-label="Go to previous page"
            >
              Prev
            </button>
          </li>

          {/* Page Numbers & Ellipses */}
          {paginationRange.map((pageNumber, index) => {
            if (pageNumber === DOTS) {
              return (
                <li key={index} className={`${btnBase} text-gray-500`}>
                  &#8230;
                </li>
              );
            }

            return (
              <li key={index}>
                <button
                  onClick={() => onPageChange(pageNumber as number)}
                  className={`${btnBase} ${
                    pageNumber === currentPage ? btnActive : btnNormal
                  }`}
                  aria-current={pageNumber === currentPage ? 'page' : undefined}
                >
                  {pageNumber}
                </button>
              </li>
            );
          })}

          {/* Next Page Button */}
          <li>
            <button
              onClick={() => onPageChange(currentPage + 1)}
              disabled={currentPage === totalPages || totalPages === 0}
              className={`${btnBase} ${btnNormal} ${
                (currentPage === totalPages || totalPages === 0) ? btnDisabled : ''
              }`}
              aria-label="Go to next page"
            >
              Next
            </button>
          </li>
        </ul>
      </nav>

      {/* RIGHT SIDE: Page Info */}
      <div className="text-sm text-gray-400">
        Page {currentPage} of {totalPages > 0 ? totalPages : 1} 
        <span className="hidden sm:inline"> (Total: {totalRows} rows)</span>
      </div>
    </div>
  );
};