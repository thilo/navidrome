import { useCallback, useState } from 'react'
import { useDataProvider, useNotify } from 'react-admin'
import httpClient from '../dataProvider/httpClient'
import { REST_URL } from '../consts'

// Toggles the hidden flag of a song or album through PUT /api/{resource}/{id}/hidden, then
// refetches the record so the UI reflects the new state.
export const useToggleHidden = (resource, record = {}) => {
  const [loading, setLoading] = useState(false)
  const dataProvider = useDataProvider()
  const notify = useNotify()
  const id = record.mediaFileId || record.id

  const toggleHidden = useCallback(() => {
    setLoading(true)
    return httpClient(`${REST_URL}/${resource}/${id}/hidden`, {
      method: 'PUT',
      body: JSON.stringify({ hidden: !record.hidden }),
    })
      .then(() => dataProvider.getOne(resource, { id }))
      .catch(() => notify('ra.page.error', { type: 'warning' }))
      .finally(() => setLoading(false))
  }, [resource, id, record.hidden, dataProvider, notify])

  return [toggleHidden, loading]
}
