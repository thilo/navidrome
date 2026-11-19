import { useCallback, useState } from 'react'
import { useNotify, useRefresh } from 'react-admin'
import httpClient from '../dataProvider/httpClient'
import { REST_URL } from '../consts'

// Toggles the hidden flag of a song or album through PUT /api/{resource}/{id}/hidden, then
// reloads the current view so lists drop or dim the item.
export const useToggleHidden = (resource, record = {}) => {
  const [loading, setLoading] = useState(false)
  const refresh = useRefresh()
  const notify = useNotify()
  const id = record.mediaFileId || record.id

  const toggleHidden = useCallback(() => {
    setLoading(true)
    return httpClient(`${REST_URL}/${resource}/${id}/hidden`, {
      method: 'PUT',
      body: JSON.stringify({ hidden: !record.hidden }),
    })
      .then(() => refresh())
      .catch(() => notify('ra.notification.http_error', { type: 'warning' }))
      .finally(() => setLoading(false))
  }, [resource, id, record.hidden, refresh, notify])

  return [toggleHidden, loading]
}
