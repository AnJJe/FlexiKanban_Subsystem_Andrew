/**
 * @module ViewsValidatedInputField
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import Visibility from '@mui/icons-material/Visibility';
import VisibilityOff from '@mui/icons-material/VisibilityOff';
import React, { useEffect, useState } from 'react';
import { InputFieldProps } from "..//types/input-field.ts";
import './input-field.scss';

/**
 * Компонент ValidatedInputField.
 */
export const ValidatedInputField: React.FC<InputFieldProps & {
    onBlurValidate?: (value: string) => string;
}> = ({
    type,
    label,
    value,
    onChange,
    error,
    required = false,
    onBlurValidate
}) => {
        const [touched, setTouched] = useState(false);
        const [localError, setLocalError] = useState<string | undefined>(error);
        const [showPassword, setShowPassword] = useState(false);
        const isPassword = type === 'password';

        useEffect(() => {
            setLocalError(error);
        }, [error]);

        const handleTogglePassword = () => {
            setShowPassword(!showPassword);
        };

        const handleBlur = () => {
            setTouched(true);
            if (onBlurValidate) {
                const err = onBlurValidate(value);
                setLocalError(err || undefined);
            }
        };

        return (
            <div className="input-field">
                <label className="input-label">
                    {label}
                    {required && <span className="required">*</span>}
                    <div className="input-wrapper">
                        <input
                            type={isPassword ? (showPassword ? 'text' : 'password') : type}
                            value={value}
                            onChange={(e) => {
                                onChange(e);
                                if (touched && onBlurValidate) {
                                    setLocalError(onBlurValidate(e.target.value) || undefined);
                                }
                            }}
                            onBlur={handleBlur}
                            className={`input-field-input ${localError ? 'error' : ''}`}
                        />
                        {isPassword && (
                            <button
                                type="button"
                                className="password-toggle"
                                onClick={handleTogglePassword}
                                aria-label={showPassword ? "Hide password" : "Show password"}
                            >
                                {showPassword ? <VisibilityOff /> : <Visibility />}
                            </button>
                        )}
                    </div>
                </label>
                {localError && <div className="error-message">{localError}</div>}
            </div>
        );
    };
