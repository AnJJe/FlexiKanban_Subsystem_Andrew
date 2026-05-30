/**
 * @module ViewsInputField
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import Visibility from '@mui/icons-material/Visibility';
import VisibilityOff from '@mui/icons-material/VisibilityOff';
import React, { useState } from 'react';

import { InputFieldProps } from "../types/input-field.ts";
import './input-field.scss';

/**
 * Компонент InputField.
 */
export const InputField: React.FC<InputFieldProps> = ({
    type,
    label,
    value,
    onChange,
    error,
    required = false,
    disabled = false,
}) => {
    const [showPassword, setShowPassword] = useState(false);
    const isPassword = type === 'password';

    const handleTogglePassword = () => {
        setShowPassword(!showPassword);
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
                        onChange={onChange}
                        className={`input-field-input ${error ? 'error' : ''}`}
                        disabled={disabled}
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
            {error && <div className="error-message">{error}</div>}
        </div>
    );
};