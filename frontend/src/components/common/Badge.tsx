import clsx from 'clsx';
import type { EventStatus } from '../../types';

interface BadgeProps {
  children: React.ReactNode;
  variant?: 'default' | 'success' | 'warning' | 'error' | 'info';
  size?: 'sm' | 'md';
}

export function Badge({ children, variant = 'default', size = 'sm' }: BadgeProps) {
  const variantStyles = {
    default: 'bg-gray-100 text-gray-800',
    success: 'bg-green-100 text-green-800',
    warning: 'bg-yellow-100 text-yellow-800',
    error: 'bg-red-100 text-red-800',
    info: 'bg-blue-100 text-blue-800',
  };

  const sizeStyles = {
    sm: 'px-2 py-0.5 text-xs',
    md: 'px-2.5 py-1 text-sm',
  };

  return (
    <span
      className={clsx(
        'inline-flex items-center font-medium rounded-full',
        variantStyles[variant],
        sizeStyles[size]
      )}
    >
      {children}
    </span>
  );
}

// Status badge helper
export function StatusBadge({ status }: { status: EventStatus }) {
  const statusConfig: Record<EventStatus, { label: string; variant: BadgeProps['variant'] }> = {
    NEW: { label: 'New', variant: 'info' },
    CLASSIFIED: { label: 'Classified', variant: 'default' },
    PROCESSING: { label: 'Processing', variant: 'warning' },
    WAITING: { label: 'Waiting', variant: 'warning' },
    PROCESSED: { label: 'Processed', variant: 'success' },
    REOPENED: { label: 'Reopened', variant: 'error' },
  };

  const config = statusConfig[status] || { label: status, variant: 'default' };

  return <Badge variant={config.variant}>{config.label}</Badge>;
}

// Priority badge helper
export function PriorityBadge({ priority }: { priority: number }) {
  const priorityConfig: Record<number, { label: string; variant: BadgeProps['variant'] }> = {
    1: { label: 'P1 - Critical', variant: 'error' },
    2: { label: 'P2 - High', variant: 'warning' },
    3: { label: 'P3 - Medium', variant: 'info' },
    4: { label: 'P4 - Low', variant: 'default' },
  };

  const config = priorityConfig[priority] || { label: `P${priority}`, variant: 'default' };

  return <Badge variant={config.variant}>{config.label}</Badge>;
}
