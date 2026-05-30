/**
 * @module FriendInviteIndex
 * @description Точка входа публичной страницы friend-invite: связывает presenter и view.
 */

import { useFriendInvitePresenter } from './hooks/useFriendInvite';
import { FriendInviteView } from './views/FriendInvite.view';

/**
 * Контейнер страницы friend-invite.
 * @returns Связка presenter-хука и view-компонента страницы
 */
const FriendInvite = () => {
    const props = useFriendInvitePresenter();
    return <FriendInviteView {...props} />;
};

export default FriendInvite;
