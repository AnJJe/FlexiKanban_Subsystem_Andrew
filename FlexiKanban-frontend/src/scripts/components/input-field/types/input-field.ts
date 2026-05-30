/**
 * @module TypesInputField
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

export interface InputFieldProps {
    type: string;
    label: string;
    value: string;
    onChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
    error?: string;
    required?: boolean;
    disabled?: boolean;
}
