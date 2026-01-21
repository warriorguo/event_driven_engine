import { create } from 'zustand';
import type { Processor, CreateProcessorRequest, UpdateProcessorRequest } from '../types';
import { processorsApi } from '../api/client';

interface ProcessorState {
  processors: Processor[];
  selectedProcessor: Processor | null;
  loading: boolean;
  error: string | null;

  // Actions
  fetchProcessors: (enabledOnly?: boolean) => Promise<void>;
  createProcessor: (data: CreateProcessorRequest) => Promise<Processor>;
  updateProcessor: (name: string, data: UpdateProcessorRequest) => Promise<void>;
  deleteProcessor: (name: string) => Promise<void>;
  toggleProcessor: (name: string) => Promise<void>;
  selectProcessor: (processor: Processor | null) => void;
  clearError: () => void;
}

export const useProcessorStore = create<ProcessorState>((set, get) => ({
  processors: [],
  selectedProcessor: null,
  loading: false,
  error: null,

  fetchProcessors: async (enabledOnly = false) => {
    set({ loading: true, error: null });
    try {
      const processors = await processorsApi.list(enabledOnly);
      set({ processors, loading: false });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
    }
  },

  createProcessor: async (data: CreateProcessorRequest) => {
    set({ loading: true, error: null });
    try {
      const processor = await processorsApi.create(data);
      set({ processors: [...get().processors, processor], loading: false });
      return processor;
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  updateProcessor: async (name: string, data: UpdateProcessorRequest) => {
    set({ loading: true, error: null });
    try {
      const processor = await processorsApi.update(name, data);
      set({
        processors: get().processors.map(p => p.name === name ? processor : p),
        selectedProcessor: get().selectedProcessor?.name === name ? processor : get().selectedProcessor,
        loading: false,
      });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  deleteProcessor: async (name: string) => {
    set({ loading: true, error: null });
    try {
      await processorsApi.delete(name);
      set({
        processors: get().processors.filter(p => p.name !== name),
        selectedProcessor: get().selectedProcessor?.name === name ? null : get().selectedProcessor,
        loading: false,
      });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  toggleProcessor: async (name: string) => {
    set({ loading: true, error: null });
    try {
      const processor = await processorsApi.toggle(name);
      set({
        processors: get().processors.map(p => p.name === name ? processor : p),
        selectedProcessor: get().selectedProcessor?.name === name ? processor : get().selectedProcessor,
        loading: false,
      });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  selectProcessor: (processor: Processor | null) => {
    set({ selectedProcessor: processor });
  },

  clearError: () => set({ error: null }),
}));
