/**
 * @module ComponentsAnimatedautocompletepopper
 * @description Переиспользуемый компонент или локальный UI-блок приложения.
 */

import React from 'react';
import { Fade, Popper } from '@mui/material';

/**
 * Компонент AnimatedAutocompletePopper.
 */
export const AnimatedAutocompletePopper = (props: React.ComponentProps<typeof Popper>) => {
    const popperContentProps = props as unknown as React.HTMLAttributes<HTMLDivElement>;

    return (
        <Popper {...props} transition>
            {({ TransitionProps }) => (
                <Fade {...TransitionProps} timeout={300}>
                    <div {...popperContentProps} />
                </Fade>
            )}
        </Popper>
    );
};
